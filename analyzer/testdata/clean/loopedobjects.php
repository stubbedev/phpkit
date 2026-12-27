<?php

namespace Clean\LoopedObjects;

final class Box
{
    public int|string $held = 0;

    public function change(): void
    {
        $this->held = 'q';
    }

    public function changed(): bool
    {
        $this->held = 'q';

        return true;
    }
}

/** @param list<Box> $boxes */
function changedInLoop(array $boxes): bool
{
    $same = true;
    foreach ($boxes as $box) {
        $box->held = 1;
        $held = &$box->held;
        $boxes[0]->change();
        $same = $held === 1;
    }

    return $same;
}

/** @param list<Box> $boxes */
function changedByLoop(array $boxes): bool
{
    $boxes[0]->held = 1;
    $held = &$boxes[0]->held;
    foreach ($boxes as $box) {
        $box->change();
    }

    return $held === 1;
}

/** @param list<Box> $boxes */
function unreferencedInLoop(array $boxes): bool
{
    $same = true;
    foreach ($boxes as $box) {
        $box->held = 1;
        $boxes[0]->change();
        $same = $box->held === 1;
    }

    return $same;
}

/** @param list<Box> $boxes */
function unreferencedByLoop(array $boxes): bool
{
    $boxes[0]->held = 1;
    foreach ($boxes as $box) {
        $box->change();
    }

    return $boxes[0]->held === 1;
}

/** @param list<Box> $boxes */
function writtenInLoop(array $boxes): bool
{
    $same = true;
    foreach ($boxes as $box) {
        $box->held = 1;
        $held = &$box->held;
        $boxes[0]->held = 'q';
        $same = $held === 1;
    }

    return $same;
}

/** @param list<Box> $boxes */
function writtenByLoop(array $boxes): bool
{
    $boxes[0]->held = 1;
    $held = &$boxes[0]->held;
    foreach ($boxes as $box) {
        $box->held = 'q';
    }

    return $held === 1;
}

/** @param list<Box> $boxes */
function changedSome(array $boxes): bool
{
    $boxes[0]->held = 1;
    foreach ($boxes as $box) {
        $box->changed();
    }

    return $boxes[0]->held === 1;
}

/** @param list<Box> $boxes */
function writtenQuoted(array $boxes): bool
{
    $same = true;
    foreach ($boxes as $box) {
        $box->held = 1;
        $boxes[0]->{'held'} = 'q';
        $same = $box->held === 1;
    }

    return $same;
}
