<?php

namespace LentThroughCalls;

final class Sink
{
    /** @param list<int> $a */
    public function take(array &$a): bool
    {
        $a = [];

        return true;
    }

    /** @param list<int> $a */
    public function look(array $a): bool
    {
        return $a !== [];
    }

    /** @param list<int> $a */
    public static function takeStatic(array &$a): bool
    {
        $a = [];

        return true;
    }
}

final class More
{
    /** @var list<int> */
    private array $a = [];

    private Sink $sink;

    /** @var list<int> */
    private array $b = [];

    private int $n = 0;

    public function __construct(Sink $sink)
    {
        $this->sink = $sink;
    }

    private function viaProperty(): bool
    {
        return $this->sink->take($this->a);
    }

    private function viaPropertyByValue(): bool
    {
        return $this->sink->look($this->a);
    }

    private function viaVariable(Sink $s): bool
    {
        return $s->take($this->a);
    }

    private function viaVariableByValue(Sink $s): bool
    {
        return $s->look($this->a);
    }

    private function viaStatic(): bool
    {
        return Sink::takeStatic($this->a);
    }

    private function intoLoop(): bool
    {
        foreach ([1, 2] as $this->n) {
        }

        return true;
    }

    private function viaClosure(): bool
    {
        $f = function (): bool {
            return array_pop($this->a) === 1;
        };

        return $f();
    }

    private function closureKept(): \Closure
    {
        return function (): bool {
            return array_pop($this->a) === 1;
        };
    }

    private function nested(): bool
    {
        return $this->viaProperty();
    }

    private function named(): bool
    {
        return sort(flags: SORT_REGULAR, array: $this->a);
    }

    private function namedByValue(): bool
    {
        return in_array(1, $this->a, strict: true);
    }

    private function unpacked(): bool
    {
        return max(...$this->a) > 0;
    }

    private function sorted(): bool
    {
        return \sort($this->a);
    }

    private function other(): bool
    {
        return sort($this->b);
    }

    public function run(Sink $s): void
    {
        if ($this->a === []) {
            return;
        }
        $this->viaPropertyByValue();
        $this->a;
        $this->viaVariableByValue($s);
        $this->a;
        $this->namedByValue();
        $this->a;
        $this->other();
        $this->a;
        $this->unpacked();
        $this->a;
    }

    public function writes(Sink $s): void
    {
        if ($this->a !== []) {
            $this->viaProperty();
            $this->a;
        }
        if ($this->a !== []) {
            $this->viaVariable($s);
            $this->a;
        }
        if ($this->a !== []) {
            $this->viaStatic();
            $this->a;
        }
        if ($this->n === 0) {
            $this->intoLoop();
            $this->n;
        }
        if ($this->a !== []) {
            $this->viaClosure();
            $this->a;
        }
        if ($this->a !== []) {
            $this->closureKept();
            $this->a;
        }
        if ($this->a !== []) {
            $this->nested();
            $this->a;
        }
        if ($this->a !== []) {
            $this->named();
            $this->a;
        }
        if ($this->a !== []) {
            $this->sorted();
            $this->a;
        }
    }
}

abstract class Draining
{
    /** @var list<int> */
    private array $a = [1];

    public function drain(): bool
    {
        while ($this->a !== []) {
            $this->step();
            if ($this->a === []) {
                return true;
            }
        }

        return false;
    }

    public function step(): ?int
    {
        return array_shift($this->a);
    }
}

class Upper
{
    public function hook(): bool
    {
        return true;
    }

    public function step(): bool
    {
        return $this->hook();
    }
}

class Lower extends Upper
{
    /** @var list<int> */
    private array $a = [];

    private function fill(): bool
    {
        $this->a = [1];

        return parent::step();
    }

    public function hook(): bool
    {
        return array_pop($this->a) === 1;
    }

    public function run(): void
    {
        $this->fill();
        $this->a;
    }
}
