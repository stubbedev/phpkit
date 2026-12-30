<?php

namespace Illuminate\Support;

abstract class ServiceProvider
{
    protected function loadViewsFrom(string $path, string $namespace): void
    {
    }

    /** @param array<int|string, class-string> $components */
    protected function loadViewComponentsAs(string $prefix, array $components): void
    {
    }

    protected function callAfterResolving(string $name, callable $callback): void
    {
    }
}
