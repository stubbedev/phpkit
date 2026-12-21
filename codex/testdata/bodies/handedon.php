<?php

namespace Bodies;

class HandedOn
{
    private $a;

    private $bus;

    public function toMethod($value): void
    {
        $this->a = $value;
        $this->bus->changed($this);
    }

    public function toFunction($value): static
    {
        $this->a = $value;
        changed($this);

        return $this;
    }

    public function toConstructor($value): static
    {
        $this->a = $value;
        new Change($this);

        return $this;
    }

    public function asCallable($value): static
    {
        $this->a = $value;
        array_map([$this, 'toMethod'], []);

        return $this;
    }

    public function fromClosure($value): \Closure
    {
        $this->a = $value;

        return fn () => $this;
    }

    public function toCaller($value): static
    {
        $this->a = $value;

        return $this;
    }

    public function compared($value): bool
    {
        $this->a = $value;

        return $value === $this;
    }
}
