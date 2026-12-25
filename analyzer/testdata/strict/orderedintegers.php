<?php
namespace Strict\Orderedintegers;
/** @param int<1, 5>|null $c
 * @param int<0, max>|bool $d
 * @param int<-3, -1>|null $e */ function between(?int $c, int|bool $d, ?int $e): void { if ($c > $d) { echo 1; } if ($e < $c) { echo 2; } if ($e < 0) { echo 3; } if ($e > 0) { echo 4; } if ($d < 0) { echo 5; } if ($d >= 0) { echo 6; } }
