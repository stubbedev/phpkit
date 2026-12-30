<?php

namespace App;

final class Factory
{
    public function make(string $class): object
    {
        return new $class();
    }

    public function none(): int
    {
        return 0;
    }
}
