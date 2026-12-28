<?php

namespace SweptKeys;

final class Dispatcher
{
    private array $listeners = [];
    private array $optimized = [];

    private function optimize(string $name): void
    {
        foreach ($this->listeners[$name] as &$listeners) {
            foreach ($listeners as &$listener) {
                $closure = &$this->optimized[$name][];
                $closure = $listener;
            }
        }
    }
}
