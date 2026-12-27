<?php

namespace AliasedWrites;

class_alias(AliasOfItself::class, 'AliasedWrites\Renamed');

final class AliasOfItself
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function through(): void
    {
        Renamed::direct();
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
        $this->x = null;
        Renamed::direct();

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}
