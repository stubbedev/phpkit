<?php

namespace Natives\Lent;

abstract class Named
{
    protected function __construct(protected string $prefix)
    {
    }
}

trait Filled
{
    private string $name;

    private static array $labels = ['a' => 1, 'b' => 2, 'c' => 3, 'd' => 4, 'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8, 'i' => 9, 'j' => 10];

    private function fill(string $name): void
    {
        parent::__construct($name);
        $this->name = $name;
    }
}
