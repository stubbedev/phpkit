<?php

namespace HookedWrites;

abstract class RunsHooks
{
    protected function through(): void
    {
        $this->hook();
    }

    abstract protected function hook(): void;
}

final class Fills extends RunsHooks
{
    private ?int $x = null;

    protected function hook(): void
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
}
