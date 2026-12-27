<?php

namespace TraitWrites;

trait NamesItsUser
{
    private function through(): void
    {
        UsesTrait::direct();
    }

    private function named(): ?int
    {
        $this->x = null;
        UsesTrait::direct();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class UsesTrait
{
    use NamesItsUser;

    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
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

    public function calls(): ?int
    {
        return $this->named();
    }
}
