<?php

$x = 1;
include __DIR__ . '/config.php';
if ($x > 1) {
    return $x;
}
include __DIR__ . '/calls.php';

return $x;
