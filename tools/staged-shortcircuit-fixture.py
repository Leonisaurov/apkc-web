#!/usr/bin/env python3
"""Derive a disposable browser test from the pinned project-copy acceptance harness.

Only test fixture sources change. The staged APKC site is not edited.
"""
import json
import sys
from pathlib import Path

if len(sys.argv) != 2:
    raise SystemExit("usage: staged-shortcircuit-fixture.py <studio/prueba-build-copia.cjs>")
source = Path(sys.argv[1])
if source.name != "prueba-build-copia.cjs":
    raise SystemExit("unexpected test harness")
target = source.with_name(".prueba-build-copia-shortcircuit-review.cjs")
if target.exists():
    raise SystemExit("refusing to overwrite an existing test harness")
text = source.read_text(encoding="utf-8")
replacements = json.loads("[[\"          for(const [p,v] of Object.entries(files))await archivo(\\\"proyecto/\\\"+p,v);\",\"          const rutaJava=\\\"src/\\\"+pkg.replaceAll(\\\".\\\",\\\"/\\\")+\\\"/MainActivity.java\\\";\\n          const actividad=files[rutaJava];\\n          if(typeof actividad!==\\\"string\\\"||!actividad.includes(\\\"pulsos = pulsos + 1;\\\"))throw Error(\\\"Fixture sin incremento\\\");\\n          files[rutaJava]=actividad.replace(\\\"pulsos = pulsos + 1;\\\",\\n            \\\"if ((pulsos != 0 && 1 / pulsos >= 0) || pulsos == 0) { pulsos = pulsos + 1; }\\\");\\n          for(const [p,v] of Object.entries(files))await archivo(\\\"proyecto/\\\"+p,v);\"],[\"    await a.evaluate(async x=>{\\n      await archivo(\\\"proyectos/\\\"+x.id+\\\"/src/com/copia/uno/MainActivity.java\\\",\\\"ESTO NO ES JAVA\\\");\\n    },uno);\",\"    for(const expresion of [\\\"false && 1\\\",\\\"true || 1\\\"]){\\n      await a.evaluate(async({x,expresion})=>{\\n        const {buildProject}=await import(\\\"./app.js\\\");\\n        const fuente=buildProject({name:\\\"Copia uno\\\",package:x.pkg,template:\\\"contador\\\",minsdk:String(x.minSdk),\\n          targetsdk:String(x.targetSdk),button:true}).files[\\\"src/com/copia/uno/MainActivity.java\\\"];\\n        if(typeof fuente!==\\\"string\\\"||!fuente.includes(\\\"pulsos = pulsos + 1;\\\"))throw Error(\\\"Fixture sin incremento\\\");\\n        await archivo(\\\"proyectos/\\\"+x.id+\\\"/src/com/copia/uno/MainActivity.java\\\",\\n          fuente.replace(\\\"pulsos = pulsos + 1;\\\",\\\"if (\\\"+expresion+\\\") { pulsos = pulsos + 1; }\\\"));\\n      },{x:uno,expresion});\\n      await assert.rejects(build(a,uno.id),/no compiló/);\\n      assert.deepEqual(await a.evaluate(async copias=>Promise.all(copias.map(x=>huellaApk(x.id))),[uno,dos]),\\n        res.map(x=>x.sha256),\\\"Una operación lógica inválida no puede sustituir la última APK\\\");\\n      console.log(\\\"PASS: \\\"+expresion+\\\" rechazado y APK previa intacta\\\");\\n    }\\n    await a.evaluate(async x=>{\\n      await archivo(\\\"proyectos/\\\"+x.id+\\\"/src/com/copia/uno/MainActivity.java\\\",\\\"ESTO NO ES JAVA\\\");\\n    },uno);\"],[\"      await archivo(\\\"proyectos/\\\"+x.id+\\\"/src/com/copia/uno/MainActivity.java\\\",fuente);\",\"      await archivo(\\\"proyectos/\\\"+x.id+\\\"/src/com/copia/uno/MainActivity.java\\\",\\n        fuente.replace(\\\"pulsos = pulsos + 1;\\\",\\\"if ((pulsos != 0 && 1 / pulsos >= 0) || pulsos == 0) { pulsos = pulsos + 1; }\\\"));\"]]")
for old, new in replacements:
    if text.count(old) != 1:
        raise SystemExit("source guard failed: expected exactly one fixture insertion")
    text = text.replace(old, new, 1)
target.write_text(text, encoding="utf-8")
print("Prepared isolated browser short-circuit fixture; original and staged site unchanged.")
