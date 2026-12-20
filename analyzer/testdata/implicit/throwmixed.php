<?php

namespace App\Implicit\ThrowMixed;

function implicit($error): void
{
    throw $error;
}

function invoked($callback): void
{
    $callback();
}
