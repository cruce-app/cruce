-- Notificaciones push (cambio notificaciones-push, design D1 a D4).
-- "Quien hizo el cambio MUST NOT recibir el aviso": la base guarda quién hizo el último cambio de cada movimiento.
-- "El identificador de avisos de un teléfono MUST NOT poder leerse desde la app, desde Claude ni por la otra persona."
-- "La preferencia de avisos SHALL verla y cambiarla solo su dueña o dueño."
begin;
create extension if not exists pgtap with schema extensions;
select plan(61);

-- La sesión de cada persona tiene su mismo identificador.
create function pg_temp.as_user(p_user text) returns void language sql as $$
  select set_config('request.jwt.claims',
    '{"sub":"' || p_user || '","role":"authenticated","session_id":"' || p_user || '"}', true);
$$;
create function pg_temp.token(p_char text) returns text language sql as $$ select repeat(p_char, 64) $$;
-- Los teléfonos que devuelve push_targets, en orden.
create function pg_temp.target_tokens(p_actor text) returns text language sql as $$
  select string_agg(left(d ->> 'token', 1), ',' order by d ->> 'token')
  from jsonb_array_elements(
    public.push_targets(current_setting('t.ledger')::uuid, p_actor::uuid) -> 'devices') d
$$;

insert into auth.users (id, email) values
  ('24000000-0000-0000-0000-000000000001', 'joan@example.com'),
  ('24000000-0000-0000-0000-000000000002', 'jesus@example.com'),
  ('24000000-0000-0000-0000-000000000003', 'ana@example.com');
insert into auth.sessions (id, user_id)
  select id, id from auth.users where id::text like '24000000-%';
insert into public.profiles (id, display_name) values
  ('24000000-0000-0000-0000-000000000001', 'Joan'),
  ('24000000-0000-0000-0000-000000000002', 'Jesús'),
  ('24000000-0000-0000-0000-000000000003', 'Ana');

-- Joan tiene un cruce con Jesús y otro con Ana.
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
create temp table joan_code as select public.create_ledger_with_invite() as code;
select pg_temp.as_user('24000000-0000-0000-0000-000000000002');
select public.redeem_invite((select code from joan_code));
select set_config('t.ledger', (
  select ledger_id::text from public.ledger_members where user_id = '24000000-0000-0000-0000-000000000002'), true);
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
create temp table joan_code_2 as select public.create_ledger_with_invite() as code;
select pg_temp.as_user('24000000-0000-0000-0000-000000000003');
select public.redeem_invite((select code from joan_code_2));

-- ─────────────────────────────────────────────────────────────
-- D1. movements.updated_by lo pone la base
-- ─────────────────────────────────────────────────────────────
select has_column('public', 'movements', 'updated_by', 'movements guarda quién hizo el último cambio');

select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
set local role authenticated;
select lives_ok($$
  insert into public.movements (id, ledger_id, kind, payer_id, amount, concept, split_type, other_share_percent, created_by)
  values ('24000000-0000-0000-0000-00000000000a', current_setting('t.ledger')::uuid, 'expense',
          '24000000-0000-0000-0000-000000000001', 40000, 'Almuerzo', 'equal', 50, '24000000-0000-0000-0000-000000000001')
  $$, 'Una app que no conoce updated_by sigue anotando');
select is((select updated_by from public.movements where id = '24000000-0000-0000-0000-00000000000a'),
  '24000000-0000-0000-0000-000000000001'::uuid, 'Al anotar, updated_by es quien anota');
reset role;

select pg_temp.as_user('24000000-0000-0000-0000-000000000002');
set local role authenticated;
select lives_ok($$update public.movements set deleted_at = now(), updated_by = '24000000-0000-0000-0000-000000000001'
  where id = '24000000-0000-0000-0000-00000000000a'$$, 'Jesús elimina un gasto que anotó Joan');
select is((select updated_by from public.movements where id = '24000000-0000-0000-0000-00000000000a'),
  '24000000-0000-0000-0000-000000000002'::uuid, 'updated_by es Jesús aunque el cliente diga que fue Joan');
select is((select created_by from public.movements where id = '24000000-0000-0000-0000-00000000000a'),
  '24000000-0000-0000-0000-000000000001'::uuid, 'created_by sigue siendo Joan');
select lives_ok($$
  insert into public.movements (id, ledger_id, kind, payer_id, amount, concept, split_type, other_share_percent, created_by, updated_by)
  values ('24000000-0000-0000-0000-00000000000b', current_setting('t.ledger')::uuid, 'expense',
          '24000000-0000-0000-0000-000000000002', 60000, 'Cena', 'equal', 50, '24000000-0000-0000-0000-000000000002',
          '24000000-0000-0000-0000-000000000001')
  $$, 'Jesús anota y dice que fue Joan');
select is((select updated_by from public.movements where id = '24000000-0000-0000-0000-00000000000b'),
  '24000000-0000-0000-0000-000000000002'::uuid, 'Al anotar tampoco se puede suplantar a otra persona');
reset role;

-- Un cambio hecho desde el panel, sin sesión, no es de nadie.
select set_config('request.jwt.claims', '', true);
update public.movements set concept = 'Cena rica' where id = '24000000-0000-0000-0000-00000000000b';
select is((select updated_by from public.movements where id = '24000000-0000-0000-0000-00000000000b'), null,
  'Un cambio sin sesión deja updated_by en null');

-- ─────────────────────────────────────────────────────────────
-- D2. Registrar y borrar un teléfono
-- ─────────────────────────────────────────────────────────────
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
set local role authenticated;
select lives_ok($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce.staging')$$,
  'Joan registra su teléfono');
select lives_ok($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce.staging')$$,
  'Registrar el mismo teléfono otra vez no falla');
select lives_ok($$select public.register_device(pg_temp.token('b'), 'com.joanrojas.cruce')$$,
  'Joan registra un segundo teléfono');
select throws_ok($$select public.register_device('no-es-hex', 'com.joanrojas.cruce')$$, '22023', null,
  'Un token que no es hexadecimal se rechaza');
select throws_ok($$select public.register_device('', 'com.joanrojas.cruce')$$, '22023', null, 'Un token vacío se rechaza');
select throws_ok($$select public.register_device(null, 'com.joanrojas.cruce')$$, '22023', null, 'Un token null se rechaza');
select throws_ok($$select public.register_device(pg_temp.token('c'), 'com.otra.app')$$, '22023', null,
  'Una app que no es Cruce se rechaza');
select throws_ok($$select public.register_device(pg_temp.token('c'), null)$$, '22023', null, 'Un topic null se rechaza');

-- Nadie lee la tabla con su sesión, ni quien registró el teléfono.
select throws_ok($$select * from public.device_tokens$$, '42501', null, 'Joan no lee device_tokens');
select throws_ok($$insert into public.device_tokens (token, user_id, topic)
  values (pg_temp.token('d'), '24000000-0000-0000-0000-000000000002', 'com.joanrojas.cruce')$$, '42501', null,
  'Joan no escribe directo en device_tokens');
select throws_ok($$delete from public.device_tokens$$, '42501', null, 'Joan no borra directo en device_tokens');
reset role;
select is((select count(*) from public.device_tokens where user_id = '24000000-0000-0000-0000-000000000001'), 2::bigint,
  'Joan queda con dos teléfonos');
select ok((select relrowsecurity from pg_class where oid = 'public.device_tokens'::regclass),
  'device_tokens tiene RLS');

select pg_temp.as_user('24000000-0000-0000-0000-000000000002');
set local role authenticated;
select lives_ok($$select public.unregister_device(pg_temp.token('a'))$$, 'Jesús intenta borrar el teléfono de Joan');
reset role;
select is((select user_id from public.device_tokens where token = pg_temp.token('a')),
  '24000000-0000-0000-0000-000000000001'::uuid, 'El teléfono de Joan sigue ahí');

-- Otra persona entra en el mismo teléfono: pasa a ser suyo.
select pg_temp.as_user('24000000-0000-0000-0000-000000000003');
set local role authenticated;
select lives_ok($$select public.register_device(pg_temp.token('b'), 'com.joanrojas.cruce')$$,
  'Ana entra en el segundo teléfono de Joan');
reset role;
select is((select user_id from public.device_tokens where token = pg_temp.token('b')),
  '24000000-0000-0000-0000-000000000003'::uuid, 'Ese teléfono ahora es de Ana');

select set_config('request.jwt.claims', '{"role":"anon"}', true);
set local role anon;
select throws_ok($$select public.register_device(pg_temp.token('e'), 'com.joanrojas.cruce')$$, '42501', null,
  'Sin sesión no se registra un teléfono');
select throws_ok($$select public.unregister_device(pg_temp.token('a'))$$, '42501', null, 'Sin sesión no se borra uno');
select throws_ok($$select * from public.device_tokens$$, '42501', null, 'Sin sesión no se leen los teléfonos');
select throws_ok($$select * from public.notification_preferences$$, '42501', null, 'Sin sesión no se leen las preferencias');
reset role;

-- Se guardan los diez teléfonos más recientes de cada persona.
select pg_temp.as_user('24000000-0000-0000-0000-000000000003');
select public.register_device(lpad(n::text, 64, '0'), 'com.joanrojas.cruce') from generate_series(1, 12) n;
select is((select count(*) from public.device_tokens where user_id = '24000000-0000-0000-0000-000000000003'), 10::bigint,
  'Una persona tiene como mucho diez teléfonos registrados');
select ok(exists (select 1 from public.device_tokens where token = lpad('12', 64, '0')), 'El último registrado se queda');

-- ─────────────────────────────────────────────────────────────
-- D3. La preferencia es de cada quien
-- ─────────────────────────────────────────────────────────────
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
set local role authenticated;
select lives_ok($$insert into public.notification_preferences (user_id, movements)
  values ('24000000-0000-0000-0000-000000000001', false)$$, 'Joan apaga los avisos');
select lives_ok($$insert into public.notification_preferences (user_id, movements)
  values ('24000000-0000-0000-0000-000000000001', true)
  on conflict (user_id) do update set movements = excluded.movements$$, 'Joan los vuelve a encender');
select throws_ok($$insert into public.notification_preferences (user_id, movements)
  values ('24000000-0000-0000-0000-000000000002', false)$$, '42501', null, 'Joan no apaga los de Jesús');
reset role;
select pg_temp.as_user('24000000-0000-0000-0000-000000000002');
set local role authenticated;
select is_empty($$select * from public.notification_preferences$$, 'Jesús no ve la preferencia de Joan');
update public.notification_preferences set movements = false;
reset role;
select is((select movements from public.notification_preferences where user_id = '24000000-0000-0000-0000-000000000001'),
  true, 'Jesús no cambia la preferencia de Joan');

-- ─────────────────────────────────────────────────────────────
-- D4. A quién se le avisa
-- ─────────────────────────────────────────────────────────────
set local role service_role;
select is(public.push_targets(current_setting('t.ledger')::uuid, '24000000-0000-0000-0000-000000000002') ->> 'actor_name',
  'Jesús', 'push_targets da el nombre de quien hizo el cambio');
select is(pg_temp.target_tokens('24000000-0000-0000-0000-000000000002'), 'a',
  'Jesús hizo el cambio: solo recibe el teléfono de Joan, no los de Ana');
select is(public.push_targets(current_setting('t.ledger')::uuid, '24000000-0000-0000-0000-000000000002')
  -> 'devices' -> 0 ->> 'topic', 'com.joanrojas.cruce.staging', 'Cada teléfono viene con su app');
select is(pg_temp.target_tokens('24000000-0000-0000-0000-000000000001'), null,
  'Joan hizo el cambio: Jesús no tiene teléfonos y Joan no recibe el suyo');
select is((public.push_targets(current_setting('t.ledger')::uuid, '24000000-0000-0000-0000-000000000002') ->> 'net')::bigint,
  30000::bigint, 'Trae el saldo de quien hizo el cambio, sin contar lo eliminado');
select is(public.push_targets(current_setting('t.ledger')::uuid, '24000000-0000-0000-0000-000000000003'), null,
  'Quien no es del cruce no le avisa a nadie');
select is(public.push_targets(current_setting('t.ledger')::uuid, null), null, 'Sin autor no hay aviso');
reset role;

-- Supabase cierra la sesión en todos los teléfonos a la vez: los demás dejan de recibir avisos aunque no se borren.
delete from auth.sessions where id = '24000000-0000-0000-0000-000000000001';
set local role service_role;
select is(pg_temp.target_tokens('24000000-0000-0000-0000-000000000002'), null,
  'Un teléfono con la sesión cerrada no recibe avisos');
reset role;
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
select throws_ok($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce.staging')$$, '28000', null,
  'Con la sesión cerrada no se vuelve a registrar, aunque el token siga vigente');
select set_config('request.jwt.claims',
  '{"sub":"24000000-0000-0000-0000-000000000001","role":"authenticated"}', true);
select throws_ok($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce.staging')$$, '28000', null,
  'Un token que no dice su sesión no registra un teléfono');
insert into auth.sessions (id, user_id) values
  ('24000000-0000-0000-0000-0000000000f1', '24000000-0000-0000-0000-000000000001');
select set_config('request.jwt.claims', '{"sub":"24000000-0000-0000-0000-000000000001","role":"authenticated",'
  || '"session_id":"24000000-0000-0000-0000-0000000000f1"}', true);
select lives_ok($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce.staging')$$,
  'Joan vuelve a entrar en ese teléfono');
set local role service_role;
select is(pg_temp.target_tokens('24000000-0000-0000-0000-000000000002'), 'a', 'Con la sesión nueva vuelve a recibir avisos');
reset role;
insert into auth.sessions (id, user_id) values
  ('24000000-0000-0000-0000-000000000001', '24000000-0000-0000-0000-000000000001');

update public.notification_preferences set movements = false where user_id = '24000000-0000-0000-0000-000000000001';
set local role service_role;
select is(pg_temp.target_tokens('24000000-0000-0000-0000-000000000002'), null, 'Con los avisos apagados no hay teléfonos');
select lives_ok($$select public.forget_device(pg_temp.token('b'))$$, 'El backend olvida un teléfono que ya no existe');
reset role;
select ok(not exists (select 1 from public.device_tokens where token = pg_temp.token('b')), 'Ese teléfono queda borrado');

select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
set local role authenticated;
select throws_ok($$select public.push_targets(current_setting('t.ledger')::uuid, '24000000-0000-0000-0000-000000000002')$$,
  '42501', null, 'Con una sesión no se llama push_targets');
select throws_ok($$select public.forget_device(pg_temp.token('a'))$$, '42501', null,
  'Con una sesión no se llama forget_device');
reset role;

-- Un token de Claude no registra teléfonos ni cambia la preferencia.
insert into auth.sessions (id, user_id) values
  ('24000000-0000-0000-0000-00000000c1a0', '24000000-0000-0000-0000-000000000001');
select set_config('request.jwt.claims', '{"sub":"24000000-0000-0000-0000-000000000001","role":"authenticated",'
  || '"client_id":"claude-cliente","session_id":"24000000-0000-0000-0000-00000000c1a0"}', true),
  set_config('request.method', 'POST', true), set_config('request.path', '/rpc/register_device', true);
select throws_matching($$select public.oauth_request_guard()$$, 'appNotAllowed', 'Claude no registra teléfonos');
select set_config('request.path', '/notification_preferences', true);
select throws_matching($$select public.oauth_request_guard()$$, 'appNotAllowed', 'Claude no cambia la preferencia');

-- ─────────────────────────────────────────────────────────────
-- Cerrar sesión y borrar la cuenta
-- ─────────────────────────────────────────────────────────────
select pg_temp.as_user('24000000-0000-0000-0000-000000000001');
set local role authenticated;
select lives_ok($$select public.unregister_device(pg_temp.token('a'))$$, 'Joan cierra sesión y borra su teléfono');
reset role;
select ok(not exists (select 1 from public.device_tokens where token = pg_temp.token('a')), 'Su teléfono queda borrado');

set local role authenticated;
select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce');
select lives_ok($$select public.delete_my_account()$$, 'Joan borra su cuenta');
reset role;
select is((select count(*) from public.device_tokens where user_id = '24000000-0000-0000-0000-000000000001')
  + (select count(*) from public.notification_preferences where user_id = '24000000-0000-0000-0000-000000000001'),
  0::bigint, 'La base no conserva teléfonos ni preferencia de Joan');
select throws_matching($$select public.register_device(pg_temp.token('a'), 'com.joanrojas.cruce')$$, 'ya no existe',
  'Con la cuenta borrada no se registra un teléfono');

select * from finish();
rollback;
