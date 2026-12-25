<?php
namespace Agreed\Orderedintegers;
/** @param int<0, max>|null $c */ function a1(?int $c): void { if ($c < 0) { echo 1; } if ($c >= 0) { echo 2; } if ($c < 1) { echo 3; } if ($c < -1) { echo 4; } if (0 > $c) { echo 5; } if ($c <= -1) { echo 6; } }
/** @param int<1, max>|null $c */ function a2(?int $c): void { if ($c < 0) { echo 1; } if ($c < 1) { echo 3; } if ($c > 0) { echo 7; } if ($c <= 0) { echo 8; } if ($c == 0) { echo 9; } }
/** @param int<0, 9>|false $c */ function a3($c): void { if ($c < 0) { echo 1; } if ($c >= 0) { echo 1; } if ($c > 9) { echo 1; } }
/** @param int<0, 9>|null $c */ function a4($c): void { if ($c > 9) { echo 1; } if ($c < 10) { echo 1; } }
/** @param int<0, max>|string|null $c */ function texts($c): void { if ($c < 0) { echo 1; } if ($c >= 0) { echo 2; } }
