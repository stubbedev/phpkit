<?php

$x = 1;
if ($argc > 5) {
    return include __DIR__ . '/includesback.php';
}

return ['x' => $x];
