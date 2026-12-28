<?php

namespace Shape;

trait Bumps
{
    private int $bumps = 0;

    protected ?string $label = null;

    public function bump(): static
    {
        $this->bumps++;

        return $this;
    }

    protected function relabel(): void
    {
        $this->bump();
    }
}
