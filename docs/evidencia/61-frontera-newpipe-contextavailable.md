## §460. Frontera de NewPipe en `Fragment`/`Lifecycle`/`ViewModel` (`OnContextAvailableListener`)

Fecha 2026-11-29. Medición en copia temporal (`~/Develop/.tmp/np-invest-6FQM4U`), con el
repositorio real intacto. Sin gate, `e2e.sh`, publicación ni push.

**Comando y entorno.** La medición se corrió desde la copia materializada, con Go 1.24.0:

```sh
go test -count=1 -run '^TestZZMedicionNewPipe$' -v .
```

**Línea base sobre el pin `cb95f313…` (5713 pasos).** NewPipe cortaba escribiendo
`FragmentManagerViewModel.mIsStateSaved` sobre un objeto nulo. Salida literal del registro
(`traza2.log:9-10` de la copia):

```text
DBG WRITE androidx.fragment.app.FragmentManagerViewModel.mIsStateSaved receptor=<nil> v=0 pila=[org.schabi.newpipe.MainActivity.onCreate androidx.fragment.app.FragmentActivity.onCreate]
    zz_medicion_test.go:15: MEDICION pasos=5713 error="en androidx.fragment.app.FragmentActivity.onCreate: se escribió el campo androidx.fragment.app.FragmentManagerViewModel.mIsStateSaved en un objeto nulo" avisos=25
ok  	github.com/ajinasokan/apkc	0.357s
```

**Causa confirmada.** `dispatchOnContextAvailable` **no existe como `method_id` en el dex de
NewPipe**: R8 lo inlinó o lo eliminó, así que no hay enganche que dispare el evento. El servicio
existente `atiendeContextoDisponible` registra tres `OnContextAvailableListener` en un
`ContextAwareHelper` pero nunca los dispara; además lee los oyentes de `m.actividad` mientras el
registro los guarda en el objeto helper. Registro literal observado (`traza2.log:1-3`):

```text
DBG REGISTRA listener.clase=Landroidx/activity/ComponentActivity$$ExternalSyntheticLambda6; receptor.clase=Landroidx/activity/contextaware/ContextAwareHelper;
DBG REGISTRA listener.clase=Landroidx/fragment/app/FragmentActivity$$ExternalSyntheticLambda3; receptor.clase=Landroidx/activity/contextaware/ContextAwareHelper;
DBG REGISTRA listener.clase=Landroidx/appcompat/app/AppCompatActivity$2; receptor.clase=Landroidx/activity/contextaware/ContextAwareHelper;
```

**Medición acumulada**, siempre con el mismo comando, añadiendo servicios genéricos solo en la
copia:

| Servicio añadido en la copia | Pasos | Corte |
| --- | --- | --- |
| Ninguno (línea base) | 5713 | `FragmentManagerViewModel.mIsStateSaved` sobre nulo |
| Contexto disponible genérico | **6137** | sin «Already attached» |
| Colecciones genéricas | 6455 | `Resources.getResourceName` |
| `Resources` genérico | 6462 | `org.schabi.newpipe.MainActivity.onCreate: java.lang.NullPointerException: null`, lanzado por la app |

El servicio de contexto disponible registra con el proto
`(Landroidx/activity/contextaware/OnContextAvailableListener;)V` y dispara los
`onContextAvailable(Landroid/content/Context;)V` en orden de registro al alcanzar
`android.app.Activity.onCreate(Landroid/os/Bundle;)V`, una vez por máquina, sin fabricar estado de
ciclo de vida. El de colecciones devuelve cero del tipo declarado para `Ljava/util/*` con receptor
nulo.

**Veredicto y frontera declarada.** `error==''` **no es alcanzable con unos pocos servicios**: el
mejor resultado, 6137 pasos, deja atrás el corte de `mIsStateSaved` pero no cierra la ejecución. Se
declara **frontera la familia `Fragment`/`Lifecycle`/`ViewModel` (6137 pasos)** y el resto como
aproximaciones declaradas, no como compatibilidad conseguida. La vía siguiente concreta es cubrir
el corte inmediato que aparece después, `Resources.getResourceName` (6455 pasos), y después el
`NullPointerException` que la propia aplicación lanza en `MainActivity.onCreate` (6462 pasos),
midiendo cada servicio con el mismo comando; sin afirmar fidelidad ni `error==''` hasta que esa
medición lo muestre.
