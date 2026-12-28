<?php

declare(strict_types=1);

namespace DoubtfulWrites;

interface Listener
{
    public function changed(Counter $counter): void;
}

final class Zero implements Listener
{
    public function changed(Counter $counter): void
    {
        $counter->size = 0;
    }
}

function emptied(Counter $counter): void
{
    $counter->size = 0;
}

abstract class Base
{
    abstract public function grow(): int;

    public function grown(): int
    {
        return $this->grow();
    }
}

final class Counter extends Base
{
    public int $size = 0;

    public function __construct(private Listener $listener)
    {
    }

    public function grow(): int
    {
        return ++$this->size;
    }

    public function told(): static
    {
        $this->listener->changed($this);
        return $this;
    }

    public function handed(): static
    {
        emptied($this);
        return $this;
    }

    public function named(string $property): int
    {
        return $this->$property = 0;
    }

    public function size(): int
    {
        return $this->size;
    }

    public function afterTelling(): bool
    {
        $this->size = 3;
        $this->told();
        return $this->size === 3;
    }

    public function afterHanding(): bool
    {
        $this->size = 3;
        $this->handed();
        if ($this->size !== 3) {
            return false;
        }
        return true;
    }

    public function afterNaming(string $property): bool
    {
        $this->size = 3;
        $this->named($property);
        return $this->size === 3;
    }
}

function onAnother(Counter $counter): bool
{
    $counter->size = 3;
    $counter->told();
    return $counter->size === 3;
}

function byAbstract(Counter $counter): bool
{
    $counter->size = 3;
    $counter->grown();
    return $counter->size === 3;
}

function resultAfter(Counter $counter): bool
{
    if ($counter->size() !== 3) {
        return false;
    }
    $counter->handed();
    return $counter->size() === 3;
}

function known(Counter $counter): int
{
    $counter->size = 3;
    $counter->told();
    return $counter->size;
}
