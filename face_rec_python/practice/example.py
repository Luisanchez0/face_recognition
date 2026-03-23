#reconocimiento de emociones faciales con deep learning

import cv2
#import numpy as np
from deepface import DeepFace #type: ignore
import json



#cargar imagen
img = cv2.imread('sad2.jpg')
#analizar la imagen con deepface
result = DeepFace.analyze(
    img, actions=['emotion', 'age', 'gender', 'race'])
#imprimir el resultado
print("---Resultado del análisis facial---")

print(type(result))
#guardar el resultado en un archivo json
"""
with open("resultado.json", "w") as f:
    json.dump(result, f, indent=4, default=float)
"""
#modificar json para que solo guarde la emocion dominante

    
with open("resultado.json", "w") as f:
    json.dump(result, f, indent=4, default=float)
        #guardar mas datos dentro del json

