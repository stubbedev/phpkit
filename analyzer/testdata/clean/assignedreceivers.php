<?php

namespace Clean\AssignedReceivers;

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

function same(Box $box): Box
{
    return $box;
}

function replaced(Box $box): bool
{
    $box->held = 1;
    $held = &$box->held;
    ($box = same($box))->change();

    return $held === 1;
}

function named(Box $box): bool
{
    $box->held = 1;
    ($other = $box)->change();

    return $box->held === 1 || $other->held === 1;
}

function writtenSome(Box $box): bool
{
    $box->held = 1;
    ($other = $box)->changed();

    return $box->held === 1 || $other->held === 1;
}
