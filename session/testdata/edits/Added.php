<?php

namespace App;

final class Added extends Entity
{
    public function label(): int
    {
        return $this->id();
    }
}
