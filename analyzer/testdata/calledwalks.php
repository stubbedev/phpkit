<?php
namespace Growth;

class A
{
    public function g(): ?A { return rand(0, 1) ? $this : null; }

    public static function made(mixed $v): ?A { return $v ? new self : null; }
}

class Base
{
    protected function nothing(): void {}
}

final class Runs extends Base
{
    private ?A $n = null;

    public function __construct(private A $a, private string $s) {}

    public function __call(string $name, mixed $arguments): void { $this->n = null; }

    protected function nothing(): void {}

    private function assigns(): void { $this->n = null; }

    private function takes(self $on): void { $on->n = null; }

    private function run(): void { /* repeated */ }

    public function runs(): ?A { $this->run(); return $this->n; }
}
