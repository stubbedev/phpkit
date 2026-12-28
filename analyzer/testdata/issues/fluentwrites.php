<?php

declare(strict_types=1);

namespace FluentWrites\Kept;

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
}

final class Counter extends Base
{
    public int $size = 0;

    public function same(): static
    {
        return $this;
    }

    public function unwritten(): bool
    {
        $this->size = 3;
        $this->same();
        return $this->size === 3;
    }

    public function anotherWritten(): bool
    {
        $this->size = 3;
        $this->add();
        return $this->size === 3;
    }

    public function anotherWrittenInherited(): bool
    {
        $this->size = 3;
        $this->count();
        return $this->size === 3;
    }

    public function anotherWrittenInChain(): bool
    {
        $this->size = 3;
        $this->same()->add();
        return $this->size === 3;
    }

    public function byAnotherName(): bool
    {
        $this->size = 3;
        $same = $this->same();
        $same->size = 4;
        return $this->size === 3;
    }
}

function onAnother(Counter $counter): bool
{
    $counter->size = 3;
    $counter->same()->add();
    return $counter->size === 3;
}
