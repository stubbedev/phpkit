<?php

namespace Clean\CarriedObjects;

final class Box
{
    public int|string $held = 0;

    public ?Box $next = null;

    public function change(): void
    {
        $this->held = 'q';
    }
}

function chained(Box $box): bool
{
    $box->held = 1;
    $first = $second = $box;
    $first->change();

    return $box->held === 1;
}

function chainedWrite(Box $box): bool
{
    $box->held = 1;
    $first = $second = $box;
    $first->held = 'q';

    return $box->held === 1;
}

function filledProperty(Box $box): bool
{
    $box->held = 1;
    $box->next ??= $box;
    $box->next->change();

    return $box->held === 1;
}

function filledVariable(Box $box, ?Box $other): bool
{
    $box->held = 1;
    $other ??= $box;
    $other->change();

    return $box->held === 1;
}

function filledInChain(Box $box, ?Box $other): bool
{
    $box->held = 1;
    $first = $other ??= $box;
    $first->change();

    return $box->held === 1;
}

function chainedProperty(Box $box, Box $other): bool
{
    $box->held = 1;
    $first = $other->next = $box;
    $first->change();

    return $box->held === 1;
}

function chainedItem(Box $box): bool
{
    $box->held = 1;
    $rows = [];
    $first = $rows[] = $box;
    $first->change();

    return $box->held === 1 || $rows === [];
}

function matched(Box $box, Box $other, int $way): bool
{
    $box->held = 1;
    $first = match ($way) {
        1 => $box,
        default => $other,
    };
    $first->change();

    return $box->held === 1;
}

function chosen(Box $box, Box $other, bool $way): bool
{
    $box->held = 1;
    $first = $way ? $box : $other;
    $first->change();

    return $box->held === 1;
}

function chosenInChain(Box $box, Box $other, bool $way): bool
{
    $box->held = 1;
    $first = $way ? $second = $box : $other;
    $first->change();

    return $box->held === 1;
}

function either(Box $box, ?Box $other): bool
{
    $box->held = 1;
    $first = $other ?? $box;
    $first->change();

    return $box->held === 1;
}

function converted(Box $box): bool
{
    $box->held = 1;
    $first = (object) $box;
    $first->change();

    return $box->held === 1;
}

function silenced(Box $box): bool
{
    $box->held = 1;
    $first = @$box;
    $first->change();

    return $box->held === 1;
}

function enclosed(Box $box): bool
{
    $box->held = 1;
    $first = ($box);
    $first->change();

    return $box->held === 1;
}

function stored(Box $box): bool
{
    $box->held = 1;
    $rows = ['a' => $first = $box];
    $rows['a']->change();

    return $box->held === 1 || $first !== $box;
}

function calledOnChoice(Box $box, Box $other, bool $way): bool
{
    $box->held = 1;
    ($way ? $box : $other)->change();

    return $box->held === 1;
}

function calledOnEither(Box $box, ?Box $other): bool
{
    $box->held = 1;
    ($other ?? $box)->change();

    return $box->held === 1;
}

function calledOnMatch(Box $box, Box $other, int $way): bool
{
    $box->held = 1;
    (match ($way) {
        1 => $box,
        default => $other,
    })->change();

    return $box->held === 1;
}

function keptByFilling(Box $box, ?Box $other): bool
{
    $box->held = 1;
    $first = $other === null ? null : $box;
    $first ??= new Box();
    $first->change();

    return $box->held === 1;
}

function writtenOnMethodOfChain(Box $box): bool
{
    $box->held = 1;
    ($first = $second = $box)->change();

    return $box->held === 1 || $first !== $second;
}
