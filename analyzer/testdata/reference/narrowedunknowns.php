<?php

namespace Reference\NarrowedUnknowns;

final class Holder
{
    public mixed $value = null;
}

function tested(object $n): void
{
    if ($n instanceof Gone && is_string($n->value) && $n->value !== '') {
        echo $n->value;
        echo isset($n->value) ? 1 : 2;
        echo $n->value ?? 3;
        unset($n->value);
    }
}

function either(object $n): void
{
    if (($n instanceof Gone || $n instanceof Lost) && $n->value === 'a') {
        echo $n->value;
    }
}

function nested(Holder $h): void
{
    if ($h->value instanceof Gone && $h->value->next instanceof Lost && $h->value->next->text === 'a') {
        echo $h->value->next->text;
    }
}

function known(object $n): void
{
    if (class_exists(Gone::class) && $n instanceof Holder && $n->value === 'a') {
        echo $n->value;
    }
}
