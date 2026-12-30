# language: da
Egenskab: Ordrer

  Scenarie: En tom ordre
    Givet en butik
    Når jeg intet bestiller
    Så er prisen 0
    Men alt er godt

  Abstrakt Scenario: Flere
    Givet <antal>

    Eksempler:
      | antal |
      | 1     |
