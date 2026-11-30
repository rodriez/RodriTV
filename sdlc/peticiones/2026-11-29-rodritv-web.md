# Petición: gestionar los canales desde una pantalla (RodriTV Web)

- **Fecha:** 2026-11-29
- **Pedida por:** Rodrigo Frias
- **Iniciativa:** INI-0001

## Qué se quiere (lenguaje no técnico)
Gestionar los canales y sus señales desde el navegador, sobre todo desde un celular y una laptop: ver la lista, crear, editar (incluido el logo), activar, pausar, eliminar y ordenar. En esta versión no hace falta regenerar la lista.

## Para qué
Hoy los canales solo se pueden gestionar llamando a la API a mano; el Administrador necesita una pantalla.

## Restricciones pedidas
SPA con HTMX y JavaScript vanilla, servida por un contenedor nuevo en Go que hace de BFF entre la Web y la API, incluido en docker-compose.
