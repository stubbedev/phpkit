<?php

namespace App\Strict\SubtractedMixed;

function iterated(mixed $values): void
{
    if ($values instanceof \Countable) {
        return;
    }
    foreach ($values as $value) {
        echo $value;
    }
}

function invoked(mixed $callback): void
{
    if ($callback instanceof \Countable) {
        return;
    }
    $callback();
}

function invokedMixed(mixed $callback): void
{
    $callback();
}
