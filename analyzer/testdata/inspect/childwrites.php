<?php

namespace ChildWrites;

abstract class NamesItsChild
{
    protected function through(): void
    {
        IsNamed::direct();
    }

    protected function between(): void
    {
        IsBetween::shared();
    }
}

abstract class IsBetween extends NamesItsChild
{
    protected ?int $y = null;

    protected function shared(): void
    {
        $this->y = 1;
    }
}

final class IsNamed extends IsBetween
{
    private ?int $x = null;

    protected function direct(): void
    {
        $this->x = 1;
    }

    private function above(): void
    {
        IsBetween::shared();
    }

    public function call(): ?int
    {
        $this->x = null;
        $this->through();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }

    public function callsBetween(): ?int
    {
        $this->y = null;
        $this->between();

        if ($this->y !== null) {
            return $this->y;
        }

        return null;
    }

    public function callsAbove(): ?int
    {
        $this->y = null;
        $this->above();

        if ($this->y !== null) {
            return $this->y;
        }

        return null;
    }
}
