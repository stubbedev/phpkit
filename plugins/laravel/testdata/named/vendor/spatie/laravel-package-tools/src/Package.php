<?php

namespace Spatie\LaravelPackageTools;

class Package
{
    public function name(string $name): static
    {
        return $this;
    }

    public function hasViews(?string $namespace = null): static
    {
        return $this;
    }

    public function hasViewComponents(string $prefix, ...$viewComponentNames): static
    {
        return $this;
    }
}
