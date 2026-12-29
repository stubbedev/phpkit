<?php

namespace ReferredAlias;

class Holder
{
    public mixed $value = null;
}

function set(mixed &$target, mixed $value): void
{
    $target = $value;
}

function byCall(Holder $holder): bool
{
    $same = $holder;
    $referring = &$holder->value;
    $same->value = 1;
    set($referring, []);
    return $same->value === 1;
}

function byAssignment(Holder $holder, mixed $value): bool
{
    $same = $holder;
    $referring = &$holder->value;
    $same->value = 1;
    $referring = $value;
    return $holder->value === 1;
}

function perhapsTheSame(Holder $holder, Holder $other, bool $choice): bool
{
    $same = $choice ? $holder : $other;
    $referring = &$holder->value;
    $same->value = 1;
    set($referring, []);
    return $same->value === 1;
}
