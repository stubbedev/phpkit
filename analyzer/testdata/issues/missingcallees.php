<?php

namespace Issues\MissingCallees;

final class Runner
{
    public function given(callable $callable): void
    {
        $callable(self::missing());
    }

    public function referred(): void
    {
        $value = &self::missing();
        echo $value;
    }

    public function named(callable $callable, string $name): void
    {
        $callable($this->missing(), missing(), Missing::make(), self::{$name}());
    }
}
