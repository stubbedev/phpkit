<?php

namespace Resting;

function including(): bool
{
    $written = 1;
    include __DIR__ . '/included.php';

    return $written === 1;
}
