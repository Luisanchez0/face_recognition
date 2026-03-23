import cv2
from deepface import DeepFace #type: ignore
import os
import mysql.connector

IMAGE_EXTS = {".jpg", ".jpeg", ".png"}
rute_images = "../images"

def conectar_bd():
    try:
        conexion = mysql.connector.connect(
            host="localhost",
            port=3306,
            user="root",
            password="luismanuel08",
            database="face_recognition",
            ssl_disabled=True
        )
        print("Conexión exitosa a la base de datos")
        return conexion
    except mysql.connector.Error as err:
        print(f"Error al conectar a la base de datos: {err}")
        return None

def analizar_imagenes(rute_images):
    conexion = conectar_bd()
    if conexion is None:
        return
    cursor = conexion.cursor()
    for filename in os.listdir(rute_images):
        ext = os.path.splitext(filename)[1].lower()
        if ext in IMAGE_EXTS:
            img_path = os.path.join(rute_images, filename)
            print(f"\nAnalizando imagen: {filename}")
            img = cv2.imread(img_path)
            try:
                result = DeepFace.analyze(
                    img,
                    actions=['emotion', 'age', 'gender', 'race'],
                    enforce_detection=False
                )
                emocion = result[0]['dominant_emotion']
                edad = result[0]['age']
                genero = result[0]['dominant_gender']
                raza = result[0]['dominant_race']

                insert_query = """
                INSERT INTO resultados 
                (filename, dominant_emotion, age, gender, race)
                VALUES (%s, %s, %s, %s, %s)
                """

                cursor.execute(insert_query, (
                    filename,
                    emocion,
                    edad,
                    genero,
                    raza
                ))
            except Exception as e:
                print(f"No se pudo analizar {filename}: {e}")

    conexion.commit()
    cursor.close()
    conexion.close()

    print("\nProceso terminado")

if __name__ == "__main__":
    analizar_imagenes(rute_images)