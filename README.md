# Face Recognition

Proyecto académico que combina reconocimiento facial en Python con una consola web en Go para consultar los resultados almacenados en MySQL.

## Resumen

El flujo general del proyecto es:

1. Un script en Python analiza las imágenes de la carpeta `images/` usando DeepFace.
2. Los resultados del análisis se guardan en una base de datos MySQL llamada `face_recognition`.
3. Un servidor web en Go expone una interfaz para ejecutar consultas SQL y visualizar imágenes relacionadas.

## Estructura Principal

- `face_rec_python/`: scripts de reconocimiento facial con DeepFace.
- `backend_go/`: backend HTTP, compilador simple de consultas y frontend estático.
- `images/`: imágenes que se analizan y también se muestran en la galería.
- `deepface/`: copia local de la librería DeepFace.
- `venv/`: entorno virtual de Python local.

## Componentes

### 1. Procesamiento de imágenes en Python

Archivo principal: [face_rec_python/main_face_r.py]

Este script:

- recorre la carpeta `../images`
- filtra archivos `.jpg`, `.jpeg` y `.png`
- analiza cada imagen con DeepFace
- extrae `dominant_emotion`, `age`, `dominant_gender` y `dominant_race`
- inserta los resultados en MySQL

La conexión está configurada localmente contra:

- host: `localhost`
- puerto: `3306`
- base de datos: `face_recognition`

## 2. Backend en Go

Archivo principal: [backend_go/main.go]

El backend ofrece estos endpoints:

- `POST /query`: ejecuta una consulta SQL enviada desde la interfaz
- `GET /history`: devuelve el historial reciente de consultas
- `GET /images`: lista las imágenes disponibles
- `/assets/images/*`: sirve las imágenes de la carpeta `images/`
- `/`: sirve la interfaz web

Además, guarda en memoria un historial de hasta 50 consultas.

## 3. Compilador 

Carpeta: [backend_go/compiler]
El proyecto incluye un compilador pequeño para validar la consulta antes de enviarla a MySQL:

- `lexer.go`: tokeniza palabras clave como `SELECT` y `FROM`
- `parser.go`: acepta actualmente consultas con forma `SELECT columna FROM tabla` o `SELECT * FROM tabla`
- `semantic.go`: valida columnas permitidas

Columnas válidas actualmente:

- `filename`
- `age`
- `gender`
- `dominant_emotion`
- `race`

Importante: aunque el lexer reconoce tokens como `WHERE`, `AND`, `OR`, números y strings, el parser actual todavía no procesa esas expresiones.

## 4. Frontend web

Archivos principales:

- [backend_go/static/index.html]
- [backend_go/static/app.js]
- [backend_go/static/style.css]

La interfaz permite:

- escribir consultas SQL
- ver resultados en tabla
- revisar historial de ejecuciones
- mostrar imágenes cuando la consulta devuelve la columna `filename`

## Base de Datos 

La tabla usada para insertar resultados es `resultados`, con columnas como:

- `filename`
- `dominant_emotion`
- `age`
- `gender`
- `race`


## Cómo Ejecutarlo

### Python

Desde `face_rec_python/`:

```bash
python main_face_r.py
```

Esto analiza las imágenes y guarda los resultados en MySQL.

### Go

Desde `backend_go/`:

```bash
go run .
```

Luego abre en el navegador:

```text
http://localhost:8080
```

## Dependencias Detectadas

- Python:
  - `opencv-python`
  - `mysql-connector-python`
  - `deepface`
- Go:
  - `github.com/go-sql-driver/mysql`

## Instalacion
- Crea un entorno Virtual de Python
- Activa tu ernorno virtual
- Ejecuta pip install -r requirements.txt


