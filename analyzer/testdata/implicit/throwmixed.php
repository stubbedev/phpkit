<?php

namespace App\Implicit\ThrowMixed;

function implicit($error): void
{
    throw $error;
}
