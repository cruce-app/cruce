import SwiftUI

/// Raíz de composición: arma los stores y los inyecta en el `Environment`.
@main
struct CruceApp: App {
    @State private var stores: AppStores
    /// iOS entrega el identificador del teléfono y los avisos tocados solo a un `UIApplicationDelegate`.
    @UIApplicationDelegateAdaptor(PushDelegate.self) private var pushDelegate

    init() {
        #if DEBUG
            // En Debug la app arranca con Supabase local, o con los datos de ejemplo de la pantalla
            // pedida con `-screen`.
            _stores = State(initialValue: DebugScreen.current?.makeStores() ?? .live())
        #else
            _stores = State(initialValue: .live())
        #endif
    }

    var body: some Scene {
        WindowGroup {
            root
                .cruceStores(stores)
                .preferredColorScheme(.light)
                // El texto crece con el sistema hasta accessibility1; más allá rompe el diseño.
                .dynamicTypeSize(...DynamicTypeSize.accessibility1)
                // Los parches dependen de quién entró: se cargan al arrancar y otra vez cada vez que cambia la
                // sesión (al entrar con el código, la carga del arranque ya pasó sin sesión).
                .task(id: stores.session.userID) { await stores.parches.load() }
                .onAppear { pushDelegate.connect(to: stores.notifications) }
        }
    }

    @ViewBuilder
    private var root: some View {
        #if DEBUG
            if let screen = DebugScreen.current {
                screen.rootOverride(for: stores)
            } else {
                RootView()
            }
        #else
            RootView()
        #endif
    }
}
