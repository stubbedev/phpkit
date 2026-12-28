<?php

declare(strict_types=1);

namespace FluentWrites;

trait Steps
{
    private int $steps = 0;

    public function step(): static
    {
        $this->steps++;
        return $this;
    }
}

class Base
{
    protected int $total = 0;

    public function add(): static
    {
        $this->total++;
        return $this;
    }

    public function count(): int
    {
        return ++$this->total;
    }

    public function same(): static
    {
        return $this;
    }
}

final class Counter extends Base
{
    use Steps;

    public int $size = 0;

    public function grow(): static
    {
        $this->size++;
        return $this;
    }

    public function add(): static
    {
        parent::add();
        return $this;
    }

    private function renamed(): int
    {
        $same = $this->same();
        $same->size = 9;
        return 1;
    }

    private function direct(): int
    {
        $this->same()->size = 9;
        return 1;
    }

    private function given(): static
    {
        return $this->same();
    }

    private function renamedLater(): int
    {
        $given = $this->given();
        $given->size = 9;
        return 1;
    }

    public function own(): bool
    {
        $this->size = 3;
        $this->grow();
        return $this->size === 3;
    }

    public function chained(): bool
    {
        $this->size = 3;
        $this->same()->grow();
        return $this->size === 3;
    }

    public function inherited(): bool
    {
        $this->total = 3;
        $this->count();
        return $this->total === 3;
    }

    public function throughParent(): bool
    {
        $this->total = 3;
        $this->add();
        return $this->total === 3;
    }

    public function fromTrait(): bool
    {
        $this->steps = 3;
        $this->step();
        return $this->steps === 3;
    }

    public function byAnotherName(): bool
    {
        $this->size = 3;
        $same = $this->same();
        $same->grow();
        return $this->size === 3;
    }

    public function renamedInside(int $way): bool
    {
        $this->size = 3;
        if ($way === 1) {
            $this->renamed();
        } elseif ($way === 2) {
            $this->direct();
        } else {
            $this->renamedLater();
        }
        return $this->size === 3;
    }
}

function onAnother(Counter $counter): bool
{
    $counter->size = 3;
    $counter->grow();
    return $counter->size === 3;
}

function chainedOnAnother(Counter $counter): bool
{
    $counter->size = 3;
    $counter->same()->grow();
    return $counter->size === 3;
}

function byAnotherName(Counter $counter): bool
{
    $counter->size = 3;
    $same = $counter->same();
    $same->grow();
    return $counter->size === 3;
}
