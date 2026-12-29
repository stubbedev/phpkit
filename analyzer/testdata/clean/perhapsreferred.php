<?php

declare(strict_types=1);

namespace PerhapsReferred;

final class Holder
{
    public mixed $u = null;
}

function set(mixed &$to, mixed $value): void
{
    $to = $value;
}

function ofSameObject(bool $refers): bool
{
    $holder = new Holder();
    $same = $holder;
    $to = null;
    if ($refers) {
        $to = &$holder->u;
    }
    $same->u = 1;
    set($to, []);

    return $holder->u === 1;
}
