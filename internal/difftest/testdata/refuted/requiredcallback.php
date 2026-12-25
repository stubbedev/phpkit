<?php

use Symfony\Component\Process\Process;

try {
    (new Process(['a']))->waitUntil(null);
} catch (TypeError) {
    return true;
}

return false;
