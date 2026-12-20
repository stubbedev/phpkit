<?php

namespace App\DynamicNew;

/** @param class-string<\Missing\Thing> $class */
function missing(string $class): object
{
    return new $class();
}
