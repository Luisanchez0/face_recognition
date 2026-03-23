CREATE DATABASE face_recognition;

USE face_recognition;

CREATE TABLE `resultados` (
  `id` int NOT NULL AUTO_INCREMENT,
  `filename` varchar(255) DEFAULT NULL,
  `dominant_emotion` varchar(50) DEFAULT NULL,
  `age` int DEFAULT NULL,
  `gender` varchar(10) DEFAULT NULL,
  `race` varchar(20) DEFAULT NULL,
  PRIMARY KEY (`id`)
)