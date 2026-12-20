<?php

namespace App\Strict\ThrowMixed;

function explicit(mixed $error): void
{
    throw $error;
}

function narrowed(mixed $error): void
{
    if ($error instanceof \Countable) {
        return;
    }
    throw $error;
}

function implicit($error): void
{
    throw $error;
}
