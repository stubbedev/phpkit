<?php

namespace Loose\Ruledoutunknowns;

/** @return string */
function documented(mixed $v)
{
    if (is_string($v)) {
        return 'a';
    }

    return $v;
}

/** @return string|null */
function nullable(mixed $v)
{
    if (is_string($v)) {
        return 'a';
    }

    return $v;
}

function handed(mixed $v): void
{
    if (!is_array($v)) {
        count($v);
        strlen($v);
    }
}

class Holder
{
    public string $native = '';

    /** @var string */
    public $documented = '';
}

function assigned(mixed $v, int $i, Holder $h): void
{
    $h->native = $i;
    $h->documented = $i;
    if (is_string($v)) {
        return;
    }
    $h->native = $v;
    $h->documented = $v;
}
