<?php

namespace App\ThisEscapes;

final class Untouched
{
    private ?string $name = null;

    private int $count = 0;

    public function bump(): void
    {
        $this->count = max(1, $this->count);
    }

    public function reset(): void
    {
        $this->name = null;
    }

    public function length(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->bump();
        return strlen($this->name);
    }
}

final class FluentStatic
{
    private ?string $name = null;

    private int $count = 0;

    public function bump(): static
    {
        $this->count = 1;
        return $this;
    }

    public function length(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->bump();
        return strlen($this->name);
    }
}

final class ThroughSelf
{
    private ?string $name = null;

    private int $count = 0;

    public function length(): int
    {
        if ($this->name === null) {
            return 0;
        }
        self::bump();
        return strlen($this->name);
    }

    private function bump(): void
    {
        $this->count = 1;
    }
}

final class LeakingCounter
{
    private ?string $name = null;

    private int $count = 0;

    public function bump(): int
    {
        $this->count = 1;
        $leaked = $this;
        return $leaked->count;
    }

    public function length(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->bump();
        return strlen($this->name);
    }
}
