<?php

declare(strict_types=1);

namespace AliasedClasses;

final class Current
{
}

interface Former
{
}

function guarded(): void
{
    if (!class_exists(Renamed::class)) {
        class_alias(Current::class, Renamed::class);
    }
}

function written(): void
{
    class_alias(Current::class, 'AliasedClasses\Written');
}

function declared(): void
{
    if (!interface_exists(Former::class)) {
        class_alias(Current::class, Former::class);
    }
}
