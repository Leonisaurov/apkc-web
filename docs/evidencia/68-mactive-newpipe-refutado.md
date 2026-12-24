## §467. Refutación de la vía de `mActive` en NewPipe (se mantiene la frontera de §462)

Fecha 2026-11-29. Medición del investigador `ses_dd6bc7b07ffeJ0S66DtJ6shBZ6` en la copia
`~/Develop/.tmp/np-mactive-d7NJH0`, con el repositorio real intacto. Sin gate, `e2e.sh`,
publicación ni push; no se tocó código ni `studio/`.

**Vía intentada.** Reabrir la frontera de §462 sembrando `mActive` con un fragmento real del dex
antes de `FragmentManagerImpl.execPendingActions`. La premisa anterior («`mActive` está nulo»)
resultó **FALSA**.

**Instrumentación.** Gancho en `previewinterprete.go:6512-6519` (`execPendingActions`,
proto `(Z)Z`) y `siembraMActivo` (~8444). Salida literal:

```text
MACTIVE instante owner=Landroidx/fragment/app/FragmentManager; proto=(Z)Z receptor=*main.objetoDalvik
MACTIVE mActive.tipo=Ljava/util/HashMap; mActive.valor=<nil> store=true method_id.Fragment=<clinit>()V idx=20353
```

En `classes.dis:1861991-1861997`, `burpActive` hace `iget mActive` → `HashMap.values()` →
`Collection.removeAll`; el campo está declarado `Ljava/util/HashMap;` (`:1861933-1861936`). Es
decir: **el campo existe y su `mapa.datos` está vacío, no nulo**. Sembrar un fragmento no puede
arreglar un receptor nulo que no era tal.

**Línea base** (servicios de `Resources` y colecciones desactivados). Comando ejecutado:

```sh
env GOTOOLCHAIN=local PATH=/home/leonisauro/sdk/go1.24.0/bin:$PATH NP_SIN_RECURSOS=1 NP_SIN_COLECCIONES=1 go test -count=1 -run '^TestZZMedicionNewPipe$' -v .
```

Salida literal de la medición:

```text
MEDICION pasos=6137 error="… FragmentManagerImpl.execPendingActions: se llamó a java.util.Collection.removeAll sobre un objeto nulo" avisos=25
```

**Diff en la copia.** Gancho añadido:

```go
if os.Getenv("NP_MACTIVE") == "1" && ref.name == "execPendingActions" && proto == "(Z)Z" { m.siembraMActivo(ref, receptor) }
```

El cuerpo lee `mFragmentStore`, halla el `field_id mActive` y el primer `method_id` de
`Landroidx/fragment/app/Fragment;`, ejecuta su `<init>()V` con `ejecutaCuerpo` y siembra
`mapa.datos`. Sin nombre de app ni estado de ciclo de vida fabricado.

**Resultado.** Salida literal:

```text
MACTIVE sembrado clase=Lorg/schabi/newpipe/fragments/list/search/SearchFragment; ctor=()V valorAhora=true
MEDICION pasos=6145 error=…Collection.removeAll… avisos=25
```

Las repeticiones 6144–6147 con otros fragmentos dieron siempre el mismo error. No se alcanza
`Resources.getResourceName` (6455) ni el NPE (6462).

**Experimento `NP_VALORES=1`.** Se delegó `HashMap.values()` en `intentaStub` desde
`stubSinCuerpo` (proto `()Ljava/util/Collection;`) y la medición no se movió. Las tres sondas no
imprimieron, así que su causa queda **INCIERTA**, no afirmada.

**Dictamen.** `frontera_reabierta: no`; §462 se mantiene. Siguiente vía concreta: instrumentar el
guardián de receptor nulo de `invoca` (`previewinterprete.go:6458-6461`) para imprimir la pila de
cuerpos y el objeto del que salió `mActive.values()`, y decidir si el arreglo está en `leeCampo`,
en el despacho de `HashMap.values` o en un stub sin cuerpo.
