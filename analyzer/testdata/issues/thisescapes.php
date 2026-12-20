<?php

namespace App\ThisEscapes;

function register(object $listener): void
{
}

final class PassedOut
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

    public function listen(): void
    {
        register($this);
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

final class CalledBack
{
    private ?string $name = null;

    private int $count = 0;

    private \Closure $callback;

    public function __construct(\Closure $callback)
    {
        $this->callback = $callback;
    }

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

    private function notify(): void
    {
        ($this->callback)($this);
    }
}

final class FluentThis
{
    private ?string $name = null;

    private int $count = 0;

    /** @return $this */
    public function bump()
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

final class Kept
{
    private ?string $name = null;

    private int $count = 0;

    public ?object $self = null;

    public function keep(): void
    {
        $this->count = 1;
        $this->self = $this;
    }

    public function length(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->keep();
        return strlen($this->name);
    }
}
