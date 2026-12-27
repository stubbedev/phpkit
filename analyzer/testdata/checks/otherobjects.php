<?php

namespace OtherObjects;

final class Box
{
    public ?int $open = 5;

    public function clear(): void
    {
        $this->open = null;
    }
}

function clearedByAnotherName(Box $box): int
{
    $same = $box;
    if ($box->open === null) {
        return 0;
    }
    $same->clear();
    return $box->open;
}

function writtenByAnotherName(Box $box): int
{
    $same = $box;
    if ($box->open === null) {
        return 0;
    }
    $box->open = null;
    return $same->open;
}

function replaced(Box $box, Box $other): int
{
    $same = $box;
    if ($same->open === null || $box->open === null) {
        return 0;
    }
    $same = $other;
    return $same->open;
}

function eitherOne(Box $box, Box $other, bool $which): int
{
    $same = $which ? $box : $other;
    if ($box->open === null) {
        return 0;
    }
    return $same->open;
}

function writtenByNameHeld(Box $box): int
{
    $name = 'open';
    if ($box->open === null) {
        return 0;
    }
    $box->$name = null;
    return $box->$name;
}
