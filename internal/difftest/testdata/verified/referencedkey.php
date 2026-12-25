<?php

final class Held
{
    public function handle(mixed &$resource): void
    {
        $resource = 1;
    }
}

final class Resource
{
    public function __construct(public mixed $resource)
    {
    }

    public function included(mixed $handler): int
    {
        if (!$this->resource instanceof Held) {
            return 0;
        }
        $this->compile($handler);
        $visited = new WeakMap();
        $visited[$this->resource] = true;

        return count($visited);
    }

    private function compile(mixed $handler): void
    {
        $handler->handle($this->resource);
    }
}
