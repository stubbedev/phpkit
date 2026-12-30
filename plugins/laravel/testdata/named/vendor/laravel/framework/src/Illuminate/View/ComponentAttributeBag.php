<?php

namespace Illuminate\View;

class ComponentAttributeBag implements \Stringable
{
    /** @param array<string, mixed> $defaults */
    public function merge(array $defaults = []): static
    {
        return $this;
    }

    public function __toString(): string
    {
        return '';
    }
}
