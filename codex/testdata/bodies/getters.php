<?php

namespace App;

final class Getters
{
    private int $kept = 0;

    public function kept(): int
    {
        return $this->kept;
    }

    public function given(int $by): int
    {
        return $this->kept;
    }

    public function computed(): int
    {
        return $this->kept + 1;
    }

    public function named(): int
    {
        return $this->{'kept'};
    }

    public function late(): int
    {
        $kept = $this->kept;

        return $kept;
    }

    public function empty(): void
    {
    }
}
