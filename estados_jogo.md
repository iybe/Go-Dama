```mermaid
graph TD;
    A[PreSelectPiece-P1];
    B[PosSelectPiece-P1];
    C[Move-P1];
    O[Win-P1];

    G{Selected Piece - P1}
    H{Selected Position Valid - P1}
    M{Has Piece Oponent To Eat - P1}
    P{Oponent Has Pieces - P1}

    A --> G
    G --> |Yes| B
    G --> |No| A

    B --> H
    H --> |Yes| C
    H --> |No| A

    C --> M
    M --> |Yes| B
    M --> |No| P

    P --> |Yes| D
    P --> |No| O 

    D[PreSelectPiece-P2];
    E[PosSelectPiece-P2];
    F[Move-P2];
    R[Win-P2]

    J{Selected Piece - P2}
    L{Selected Position Valid - P2}
    N{Has Piece Oponent To Eat - P2}
    Q{Oponent Has Pieces - P2}

    D --> J
    J --> |Yes| E
    J --> |No| D

    E --> L
    L --> |Yes| F
    L --> |No| D

    F --> N
    N --> |Yes| E
    N --> |No| Q

    Q --> |Yes| A
    Q --> |No| R