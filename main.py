import cv2
import mediapipe as mp
import pygame
import numpy as np

# Inicializar pygame
pygame.init()
WIDTH, HEIGHT = 800, 600
screen = pygame.display.set_mode((WIDTH, HEIGHT))
pygame.display.set_caption("Mini VR - Control con Mano")

# Cámara
cap = cv2.VideoCapture(0)

# MediaPipe manos
mp_hands = mp.solutions.hands
hands = mp_hands.Hands()
mp_draw = mp.solutions.drawing_utils

# Posición del objeto
obj_x, obj_y = WIDTH // 2, HEIGHT // 2
clock = pygame.time.Clock()

running = True

while running:
    clock.tick(60)
    screen.fill((20, 20, 30))

    # Leer cámara
    ret, frame = cap.read()
    if not ret:
        break

    frame = cv2.flip(frame, 1)
    rgb_frame = cv2.cvtColor(frame, cv2.COLOR_BGR2RGB)
    results = hands.process(rgb_frame)

    if results.multi_hand_landmarks:
        for hand_landmarks in results.multi_hand_landmarks:
            mp_draw.draw_landmarks(frame, hand_landmarks, mp_hands.HAND_CONNECTIONS)

            # Punto índice
            index_finger = hand_landmarks.landmark[8]
            obj_x = int(index_finger.x * WIDTH)
            obj_y = int(index_finger.y * HEIGHT)

    # Dibujar objeto VR
    pygame.draw.circle(screen, (0, 255, 150), (obj_x, obj_y), 40)

    pygame.display.flip()

    cv2.imshow("Camara", frame)

    if cv2.waitKey(1) & 0xFF == 27:
        running = False

    for event in pygame.event.get():
        if event.type == pygame.QUIT:
            running = False

cap.release()
cv2.destroyAllWindows()
pygame.quit()
