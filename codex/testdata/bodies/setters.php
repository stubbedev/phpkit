<?php

namespace Bodies;

class Setters
{
    private $a;
    private $b;

    public function plain($value): void
    {
        $this->a = $value;
    }

    public function fluent($value, $other)
    {
        $this->a = $value;
        $this->b = $other;

        return $this;
    }

    public function delegating($first, $value): static
    {
        return $this->fluent($value, $first);
    }

    public function guarded($value): void
    {
        if ($value === null || !$value->ready()) {
            throw new \LogicException();
        }
        self::plain($value);
    }

    public function leaving($value): void
    {
        if ($this->b) {
            return;
        }
        $this->a = $value;
    }

    public function conditional($value): void
    {
        if ($this->b) {
            $this->a = $value;
        }
    }

    public function overwritten($value): void
    {
        $this->a = $value;
        $this->a = null;
    }

    public function twice($value): void
    {
        $this->plain($value);
        $this->plain(null);
    }

    public function reassigned($value): void
    {
        $value = clone $value;
        $this->a = $value;
    }

    public function refilled($value): void
    {
        fill($value);
        $this->a = $value;
    }

    public function byReference(&$value): void
    {
        $this->a = $value;
    }

    public function inClosure($value): void
    {
        (function () use ($value): void {
            $this->a = $value;
        })();
    }

    public function appended($value): void
    {
        $this->a[] = $value;
        $this->b = &$value;
    }

    public function named($value): void
    {
        $this->plain(value: $value);
    }
}

final class ChainedSetters
{
    private $a;
    private $b;

    public function first($value): static
    {
        $this->a = $value;

        return $this;
    }

    public function second($value): static
    {
        $this->b = $value;

        return $this;
    }

    public function other(): self
    {
        return new self();
    }

    public function chained($value, $other): static
    {
        return $this->first($value)->second($other);
    }

    public function selfChained($value): static
    {
        return self::first($value)->second(null);
    }

    public function throughOther($value, $other): self
    {
        return $this->other()->first($value)->second($other);
    }

    public function twice($value, $other): static
    {
        return $this->first($value)->first($other);
    }
}

class OpenChainedSetters
{
    private $a;

    public function first($value): static
    {
        $this->a = $value;

        return $this;
    }

    public function chained($value): static
    {
        return $this->first($value)->first(null);
    }
}
