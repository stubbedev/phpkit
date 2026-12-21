<?php

namespace Origins;

class Router
{
    public function handle(mixed $value): int
    {
        return 1;
    }

    public static function make(string $path): self
    {
        return new self();
    }

    public function route(callable $action): void
    {
    }

    public function register(): void
    {
        $f = $this->handle(...);
        $this->route($f);
        $made = self::make(...);
        $length = strlen(...);
        $again = $f(...);
        $either = $f;
        if (rand(0, 1) === 1) {
            $either = $length;
        }
        $this->route($either);
        $plain = fn (int $x): int => $x;
        $method = \Closure::fromCallable([$this, 'handle']);
        $function = \Closure::fromCallable('strlen');
        $static = \Closure::fromCallable('Origins\Router::make');
        $wrapped = \Closure::fromCallable($f);
        $choice = \Closure::fromCallable(rand(0, 1) === 1 ? 'strlen' : [self::class, 'make']);
        $literals = rand(0, 1) === 1 ? fn (int $x): int => $x : fn (int $x): int => $x + 1;
    }
}
