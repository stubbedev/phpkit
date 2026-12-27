<?php

namespace Clean\DoubtfulReferences;

final class Box
{
    public mixed $value = null;
    /** @var array<string, mixed> */
    public array $items = [];

    public function change(): void
    {
        $this->value = 'other';
        $this->items['key'] = 'other';
    }
}

function changedByAMethod(Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = 1;
    $box->change();

    return $some === 1;
}

function assigned(Box $box, bool $flag, mixed $other): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = 1;
    $box->value = $other;

    return $some === 1;
}

function itemChangedByAMethod(Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->items['key'];
    }
    $some = 1;
    $box->change();

    return $some === 1;
}

function itemAssigned(Box $box, bool $flag, mixed $other): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->items['key'];
    }
    $some = 1;
    $box->items['key'] = $other;

    return $some === 1;
}

/** @param array<string, mixed> $items */
function itemOfAVariable(array $items, bool $flag, mixed $other): bool
{
    $some = 0;
    if ($flag) {
        $some = &$items['key'];
    }
    $some = 1;
    $items['key'] = $other;

    return $some === 1;
}

/** @param array<string, mixed> $items */
function passedByReference(array $items, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$items['key'];
    }
    $some = 1;
    change($items);

    return $some === 1;
}

function propertyPassedByReference(Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->items['key'];
    }
    $some = 1;
    change($box->items);

    return $some === 1;
}

/** @param array<string, mixed> $items */
function change(array &$items): void
{
    $items['key'] = 'other';
}

function destructured(Box $box, bool $flag, mixed $other): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = 1;
    [$box->value] = [$other];

    return $some === 1;
}

function writtenThroughAnotherName(Box $box, bool $flag): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = 1;
    $other = $box;
    $other->value = 'other';

    return $some === 1;
}

function changedThroughAnotherName(Box $box, bool $flag, mixed $held): bool
{
    $some = 0;
    if ($flag) {
        $some = &$box->value;
    }
    $some = $held;
    if ($some !== 1) {
        return false;
    }
    $other = $box;
    $other->change();

    return $some === 1;
}
