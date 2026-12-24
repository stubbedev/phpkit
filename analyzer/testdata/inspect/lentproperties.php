<?php

namespace LentProperties;

function clears(array &$a): bool
{
    $a = [];

    return true;
}

function reads(array $a): bool
{
    return $a !== [];
}

final class Stack
{
    /** @var list<int> */
    private array $a = [];

    /** @var list<int> */
    private array $b = [];

    private ?string $s = null;

    private function pop(): ?int
    {
        return array_pop($this->a);
    }

    private function look(): int
    {
        return count($this->a);
    }

    private function clear(): bool
    {
        return clears($this->a);
    }

    private function read(): bool
    {
        return reads($this->a);
    }

    private function matched(): bool
    {
        return preg_match('/a/', 'a', $this->a) === 1;
    }

    private function method(): bool
    {
        return $this->refill($this->a);
    }

    private function refill(array &$x): bool
    {
        $x = [];

        return true;
    }

    private function nested(): bool
    {
        return array_push($this->a[0], 1) > 0;
    }

    private function dynamic(callable $f): mixed
    {
        return $f($this->a);
    }

    private function looped(): bool
    {
        foreach ($this->a as &$v) {
            $v = 1;
        }

        return true;
    }

    private function aliased(): bool
    {
        $x = &$this->a;
        $x = [];

        return true;
    }

    private function overwritten(): bool
    {
        return array_pop($this->a) === 1;
    }

    public function run(): void
    {
        if ($this->a === [] || $this->b === [] || $this->s === null) {
            return;
        }
        $this->a;
        $this->look();
        $this->a;
        $this->read();
        $this->a;
        $this->pop();
        $this->a;
        $this->b;
    }

    public function one(): void
    {
        if ($this->a !== []) {
            $this->clear();
            $this->a;
        }
        if ($this->a !== []) {
            $this->matched();
            $this->a;
        }
        if ($this->a !== []) {
            $this->method();
            $this->a;
        }
        if ($this->a !== []) {
            $this->nested();
            $this->a;
        }
        if ($this->a !== []) {
            $this->dynamic(static fn (array $x): int => 1);
            $this->a;
        }
        if ($this->a !== []) {
            $this->looped();
            $this->a;
        }
        if ($this->a !== []) {
            $this->aliased();
            $this->a;
        }
    }
}

class Open
{
    /** @var list<int> */
    protected array $a = [];

    public function pop(): ?int
    {
        return array_pop($this->a);
    }

    public function run(): void
    {
        if ($this->a !== []) {
            $this->pop();
            $this->a;
        }
    }

    public function stat(): void
    {
        if ($this->a !== []) {
            self::pop();
            $this->a;
        }
    }
}

final class Closures
{
    /** @var list<int> */
    private array $a = [];

    private function shadowed(Reader $s): bool
    {
        $f = function (Taker $s): bool {
            return $s->handle($this->a);
        };

        return $f(new Taker()) && $s->handle($this->a);
    }

    private function assignedInClosure(): bool
    {
        $f = function (): void {
            foreach ([[1]] as $this->a) {
            }
        };
        $f();

        return true;
    }

    public function run(): void
    {
        if ($this->a !== []) {
            $this->shadowed(new Reader());
            $this->a;
        }
        if ($this->a !== []) {
            $this->assignedInClosure();
            $this->a;
        }
    }
}

final class Reader
{
    /** @param list<int> $a */
    public function handle(array $a): bool
    {
        return $a !== [];
    }
}

final class Taker
{
    /** @param list<int> $a */
    public function handle(array &$a): bool
    {
        $a = [];

        return true;
    }
}

final class Destructures
{
    /** @var list<int> */
    private array $a = [];

    private int $n = 1;

    private function items(): bool
    {
        [$this->n, $first] = [2, 3];

        return $first > 0;
    }

    private function shared(): bool
    {
        [&$first] = $this->a;
        $first = 0;

        return true;
    }

    private function loops(): bool
    {
        foreach ([[1, 2]] as [$this->n, $second]) {
            echo $second;
        }

        return true;
    }

    public function run(): void
    {
        if ($this->n === 1 && $this->a !== []) {
            $this->shared();
            $this->a;
            $this->n;
            $this->items();
            $this->a;
            $this->n;
        }
        if ($this->n === 1 && $this->a !== []) {
            $this->loops();
            $this->a;
            $this->n;
        }
    }
}
