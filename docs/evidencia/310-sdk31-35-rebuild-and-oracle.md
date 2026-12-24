# §310 — Reconstrucción privada de niveles 31–35

No se publica ni se habilita ningún SDK. El compilador y la ejecución de Android siguen siendo contratos separados de la superficie declarativa del SDK.

## Procedencia y generación

Se verificaron los manifiestos de fuentes y SHA-256 de los nueve niveles 27–35 con `descarga-aosp-base.sh`, preparando directorios nuevos a partir de cachés de fuentes que coincidían exactamente con el pin. Se probaron además rechazo API36 y rechazo de directorio existente sin sobrescritura. Los manifiestos base 34/35 incluyen rutas públicas verificadas contra los hashes originales. No se incorporó ningún archivo del JAR de Google.

Binario del generador usado para la medición, anterior a la incorporación de los dos nuevos manifiestos de rutas: Go 1.24.2, SHA-256 `fb83fd8fec7fdc69bebf91aa17ca9a54f1bbff45be6baeb3d682a68025da638d`. Código de generación de clases y recursos sin cambios en este lote.

| API y perfil | Entradas de clases | Recursos | Atributos | SHA-256 del JAR privado |
|---|---:|---:|---:|---|
| 31 base | 4567 | 3522 | 1754 | 358ba99a03f189c7b733d48f4d9451a387309d3bcc9afc8b9c5109e4c1a92ca5 |
| 31 9 perfiles | 5065 | 3522 | 1754 | 7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722 |
| 32 base | 4573 | 3526 | 1755 | 1f6d9aeef5d5ef3f4be1fb1649a51787252522db7e49a17c0020693462b147b4 |
| 33 base | 4774 | 3603 | 1794 | f928590c3c18d2b38c890fd164603494fde89f7cb60f267e98eb50eef2e36afa |
| 34 base | 5124 | 3758 | 1897 | f044037e37b8f87c57b72088f48c30ea85b45256383956d2c6ae070e82d0c810 |
| 35 base | 5020 | 3803 | 1919 | b2c8fa770ce2018e727dfa979abd416e74e4e4e2f15a886f30370027e62f9dd4 |

Base 31 se reconstruyó byte por byte una segunda vez. Los otros niveles base y el perfil 31 ampliado se generaron una vez en este lote. Los resultados son privados y no equivalen a compatibilidad completa.

## Perfil ampliado API31

Los nueve perfiles de fuentes públicas fijadas, cada uno con su aviso/licencia y SHA-256 del mismo tag, fueron ICU, Wi-Fi, AppSearch, Connectivity, MediaProvider, platform modules, IKE, media y Conscrypt. Se usaron los scripts existentes de descarga para el nivel 31 y sus opciones:
```sh
androidjar -in AOSP31 -out NUEVO -api 31 -tag android-12.0.0_r1 \
  -icu-aosp ICU -wifi-aosp WIFI -appsearch-aosp12 APPSEARCH \
  -connectivity-aosp CONNECTIVITY -mediaprovider-aosp PROVIDER \
  -platform-modules-aosp PLATFORM -ike-aosp IKE -media-aosp MEDIA \
  -conscrypt-aosp CONSCRYPT
```
El oráculo externo, nunca usado como entrada de generación, fue el inventario público de `prebuilts/sdk` `31/public/api/android.txt` del tag `android-14.0.0_r75`, SHA-256 `39969143d78efcf0dfee9fb1f024c6b060313651f3af8b9f218c6425809dfe24`. Auditoría `-audit-api ORACULO -audit-jar CANDIDATO -audit-json -audit-detalle`:

- 5065/5065 nombres de clase, sin nombres extras ni ausentes.
- 70409/70409 descriptores de miembros públicos/protegidos reconocidos por el parser del generador. **Corrección independiente:** 70438 declaraciones textuales válidas, 70409 coinciden y faltan 29 que el parser anterior omitía; véase §312.
- 2525 miembros adicionales en el JAR. Pendiente clasificar: no afirmar paridad de flags, firmas genéricas, constructores implícitos, recursos, membresía adicional ni implementación.

## Oráculo javac real

Compilación separada por fixture, OpenJDK 17.0.12+7 con `-source 8 -target 8 -bootclasspath JAR`. No se ejecutaron las clases compiladas ni se accedió a dispositivos.

API31 ampliada: 10 positivos compilaron (CoreDescriptorGood, Api31Type, ConnectivityWifiWitness, ICU32, WifiWitness, AppSearch12Witness, Connectivity12Witness, Conscrypt12Witness, IkeEap12Witness y MediaWitness), uno de cada clase. Tres positivos fuente **fallan**: PackageListsGood por retornos Object, EnumContractsGood por Enum sin parámetro e intrínsecos ausentes, MediaProviderWitness por Collection no parametrizada. Todos dejaron cero clases. El test FronteraApi32 rechaza correctamente el tipo Spatializer y AudioManager.getSpatializer, sin clase; API32 base acepta la misma fuente y produce una clase. API31 base también compila CoreDescriptorGood y rechaza FronteraApi32.

Conclusión: el perfil API31 cubre el inventario medido de descriptores, pero falta la semántica genérica/proyección de enum y verificación con APKC WASM. Se debe aplicar una arquitectura de transformación probada por nivel, no copiar firmas de otro nivel. El selector público permanece sin cambio.
