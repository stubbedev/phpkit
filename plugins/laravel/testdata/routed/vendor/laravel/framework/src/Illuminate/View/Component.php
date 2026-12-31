<?php

namespace Illuminate\View;

abstract class Component
{
    public string $componentName = '';

    /** @var list<string> */
    protected $except = [];

    abstract public function render(): mixed;

    public function data(): array
    {
        return [];
    }

    public function withName(string $name): static
    {
        return $this;
    }
}
