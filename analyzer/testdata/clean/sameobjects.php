<?php

namespace SameObjects;

final class Box
{
    public ?int $open = 5;

    public function __construct(private readonly ?int $fixed) {}

    public function byAnotherName(): int
    {
        if ($this->fixed === null) {
            return 0;
        }
        $self = $this;
        return $self->fixed;
    }

    public function checkedLater(): int
    {
        $self = $this;
        if ($this->open === null) {
            return 0;
        }
        return $self->open;
    }

    /** @return array<int> */
    public function inArrow(): array
    {
        if ($this->fixed === null || $this->open === null) {
            return [];
        }
        $self = $this;
        $name = 'open';
        return [
            ...array_map(fn (int $number): int => $self->fixed + $number, [1]),
            ...array_map(fn (int $number): int => $this->$name + $number, [1]),
            ...array_map(function (int $number) use ($self): int {
                return $self->fixed + $number;
            }, [1]),
            ...array_map(function (int $number) use ($name): int {
                return $this->$name + $number;
            }, [1]),
        ];
    }

    /** @return callable(): int */
    public function later(): callable
    {
        if ($this->fixed === null) {
            return fn (): int => 0;
        }
        $self = $this;
        return fn (): int => $self->fixed;
    }
}

function byAnotherName(Box $box): int
{
    if ($box->open === null) {
        return 0;
    }
    $same = $box;
    return $same->open;
}

/** @return list<int> */
function byNamesInARow(Box $box): array
{
    if ($box->open === null) {
        return [];
    }
    $second = $box;
    $third = $second;
    $fourth = $third;
    return [$third->open, $fourth->open];
}

final class Holder
{
    public function __construct(public readonly Box $box) {}
}

/** @return list<int> */
function beneathNamesInARow(Holder $holder): array
{
    if ($holder->box->open === null) {
        return [];
    }
    $second = $holder;
    $third = $second;
    $box = $third->box;
    $same = $box;
    return [$third->box->open, $box->open, $same->open];
}

function byANameLeft(Box $box): int
{
    if ($box->open === null) {
        return 0;
    }
    $second = $box;
    $third = $second;
    $second = new Box(2);
    $second->open = null;
    return $third->open;
}

function byNameHeld(Box $box): int
{
    $name = 'open';
    if ($box->open === null) {
        return 0;
    }
    return $box->$name;
}

$box = new Box(1);
echo $box->byAnotherName(), $box->checkedLater(), implode(',', $box->inArrow()), $box->later()(), byAnotherName($box), byNameHeld($box), implode(',', byNamesInARow($box)), implode(',', beneathNamesInARow(new Holder($box))), byANameLeft($box), "\n";
