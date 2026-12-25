<?php

$counted = false;
$index = 0;
try {
    while ($index < count(null)) {
        $counted = true;
        break;
    }
} catch (TypeError) {
    return !$counted;
}

return false;
