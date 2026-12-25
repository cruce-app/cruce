-- Notificaciones push (cambio notificaciones-push, CP9).
--
-- Qué agrega:
--   1. movements.updated_by: quién hizo el último cambio. Los dos miembros de un cruce pueden eliminar un movimiento,
--      así que created_by no alcanza para saber a quién avisarle.
--   2. device_tokens: los teléfonos registrados. Nadie los lee con su sesión; solo el backend, con push_targets.
--   3. notification_preferences: si la persona quiere los avisos. Sin fila, sí. No va en profiles porque ese perfil lo ve
--      la otra persona del cruce.
--   4. push_targets y forget_device: lo único que llama el backend, con la service_role.
--
-- Es aditiva: las versiones anteriores de la app no mandan updated_by y siguen igual.

-- ─────────────────────────────────────────────────────────────
-- 1. Quién hizo el último cambio
-- ─────────────────────────────────────────────────────────────

alter table public.movements add column updated_by uuid references public.profiles (id);

-- Siempre lo pone la base: lo que mande el cliente se ignora. Sin sesión (el panel), queda en null y no se avisa.
create function public.stamp_movement_author() returns trigger
language plpgsql set search_path = '' as $$
begin
  new.updated_by = auth.uid();
  return new;
end $$;

create trigger movements_stamp_author
  before insert or update on public.movements
  for each row execute function public.stamp_movement_author();

revoke all on function public.stamp_movement_author() from public, anon, authenticated;

-- ─────────────────────────────────────────────────────────────
-- 2. Teléfonos
-- ─────────────────────────────────────────────────────────────

-- La llave apunta a auth.users y no a profiles: el perfil de una cuenta borrada se conserva como lápida.
create table public.device_tokens (
  token text primary key check (token ~ '^[0-9a-f]+$' and length(token) between 32 and 400),
  user_id uuid not null references auth.users (id) on delete cascade,
  -- La sesión con la que se registró. Cerrar sesión en un teléfono la cierra en todos, y los demás no alcanzan a borrarse:
  -- push_targets solo devuelve los que tienen su sesión abierta. Sin llave foránea, para no atar la limpieza de Supabase.
  session_id uuid not null,
  -- El identificador de la app (apns-topic): uno por ambiente.
  topic text not null check (topic in ('com.joanrojas.cruce.dev', 'com.joanrojas.cruce.staging', 'com.joanrojas.cruce')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index device_tokens_user_id_idx on public.device_tokens (user_id);

-- Sin políticas y sin permisos: con una sesión no se lee ni se escribe.
alter table public.device_tokens enable row level security;
revoke all on public.device_tokens from public, anon, authenticated;

-- register_device(token, topic) → guarda este teléfono para quien tiene la sesión. Si era de otra cuenta, pasa a ser
-- suyo: un teléfono recibe solo los avisos de la sesión que tiene abierta. Se quedan los diez más recientes.
create function public.register_device(p_token text, p_topic text) returns void
language plpgsql security definer set search_path = '' as $$
declare
  v_token text := lower(coalesce(p_token, ''));
  v_session uuid;
begin
  perform public.require_session();
  -- El token de una sesión cerrada sigue sirviendo hasta una hora: aquí ya no.
  select s.id into v_session from auth.sessions s
    where s.id::text = auth.jwt() ->> 'session_id' and s.user_id = auth.uid();
  if v_session is null then
    raise exception 'Tu sesión se cerró. Vuelve a entrar' using errcode = '28000', hint = 'sessionClosed';
  end if;
  if v_token !~ '^[0-9a-f]+$'
     or length(v_token) not between 32 and 400
     or p_topic is null
     or p_topic not in ('com.joanrojas.cruce.dev', 'com.joanrojas.cruce.staging', 'com.joanrojas.cruce') then
    raise exception 'Ese teléfono no se puede registrar' using errcode = '22023', hint = 'invalidDevice';
  end if;

  insert into public.device_tokens (token, user_id, session_id, topic)
    values (v_token, auth.uid(), v_session, p_topic)
    on conflict (token) do update
      set user_id = excluded.user_id, session_id = excluded.session_id, topic = excluded.topic,
          updated_at = clock_timestamp();

  delete from public.device_tokens d
    where d.user_id = auth.uid() and d.token <> v_token
      and d.token not in (
        select k.token from public.device_tokens k
        where k.user_id = auth.uid() and k.token <> v_token
        order by k.updated_at desc, k.token desc
        limit 9);
end $$;

-- unregister_device(token) → al cerrar sesión. Solo borra un teléfono propio.
create function public.unregister_device(p_token text) returns void
language sql security definer set search_path = '' as $$
  delete from public.device_tokens where token = lower(p_token) and user_id = auth.uid();
$$;

-- ─────────────────────────────────────────────────────────────
-- 3. Preferencia
-- ─────────────────────────────────────────────────────────────

create table public.notification_preferences (
  user_id uuid primary key references auth.users (id) on delete cascade,
  -- "Cuando alguien anote un gasto": gastos, pagos y eliminados, en todos sus cruces.
  movements boolean not null default true
);

alter table public.notification_preferences enable row level security;
revoke all on public.notification_preferences from public, anon, authenticated;
grant select, insert, update on public.notification_preferences to authenticated;

create policy "ver mi preferencia de avisos" on public.notification_preferences
  for select to authenticated using (user_id = (select auth.uid()));
create policy "crear mi preferencia de avisos" on public.notification_preferences
  for insert to authenticated with check (user_id = (select auth.uid()));
create policy "cambiar mi preferencia de avisos" on public.notification_preferences
  for update to authenticated using (user_id = (select auth.uid())) with check (user_id = (select auth.uid()));

-- ─────────────────────────────────────────────────────────────
-- 4. Lo que usa el backend
-- ─────────────────────────────────────────────────────────────

-- push_targets(cruce, quién) → { actor_name, net, devices: [{ token, topic }] } para avisarle a la otra persona, o null
-- si esa persona no es del cruce. net es el saldo de quien hizo el cambio: 0 quiere decir que quedaron a paz y salvo.
create function public.push_targets(p_ledger uuid, p_actor uuid) returns jsonb
language sql stable security definer set search_path = '' as $$
  select jsonb_build_object(
    'actor_name', p.display_name,
    'net', (
      select coalesce(sum(case when m.payer_id = p_actor then m.owed_by_other else -m.owed_by_other end), 0)::bigint
      from public.movements m
      where m.ledger_id = p_ledger and m.deleted_at is null),
    'devices', (
      select coalesce(jsonb_agg(jsonb_build_object('token', d.token, 'topic', d.topic)), '[]'::jsonb)
      from public.ledger_members other
      join public.device_tokens d on d.user_id = other.user_id
      join auth.sessions s on s.id = d.session_id and s.user_id = d.user_id
        and (s.not_after is null or s.not_after > now())
      left join public.notification_preferences np on np.user_id = other.user_id
      where other.ledger_id = p_ledger and other.user_id <> p_actor and coalesce(np.movements, true)))
  from public.ledger_members me
  join public.profiles p on p.id = me.user_id
  where me.ledger_id = p_ledger and me.user_id = p_actor
$$;

-- forget_device(token) → Apple dijo que ese teléfono ya no recibe avisos.
create function public.forget_device(p_token text) returns void
language sql security definer set search_path = '' as $$
  delete from public.device_tokens where token = p_token;
$$;

revoke all on function public.register_device(text, text) from public, anon;
revoke all on function public.unregister_device(text) from public, anon;
grant execute on function public.register_device(text, text) to authenticated;
grant execute on function public.unregister_device(text) to authenticated;
revoke all on function public.push_targets(uuid, uuid) from public, anon, authenticated;
revoke all on function public.forget_device(text) from public, anon, authenticated;
grant execute on function public.push_targets(uuid, uuid) to service_role;
grant execute on function public.forget_device(text) to service_role;
