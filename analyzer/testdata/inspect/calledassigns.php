<?php

namespace CalledAssigns;

class Base
{
    protected ?int $left = null;

    protected function leave(): void
    {
        $this->left = 1;
    }
}

trait Assigns
{
    private function assigns(): void
    {
        $this->x = 1;
    }
}

function fills(?int &$into): void
{
    $into = 1;
}

function writes(Lets $to): void
{
    $to->x = 1;
}

/** @phpstan-assert !null $value */
function sure(mixed $value): void
{
    if ($value === null) {
        throw new \LogicException();
    }
}

final class Through
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        $this->direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughSelf
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        self::direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughStatic
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        static::direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughObject
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        $this::direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughNullsafe
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        $this?->direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughClassName
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        ThroughClassName::direct();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughQuotedName
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        $this->{'direct'}();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class ThroughParent extends Base
{
    private ?int $x = null;

    private function assigns(): void
    {
        parent::leave();
    }

    public function call(): mixed
    {
        $this->left = null;
        $this->assigns();

        return $this->left;
    }
}

final class ThroughClosure
{
    private ?int $x = null;

    private function direct(): void
    {
        $this->x = 1;
    }

    private function assigns(): void
    {
        $n = 0;
        (function (int &$n): void {
            $this->direct();
        })($n);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class InClosure
{
    private ?int $x = null;

    private function assigns(): void
    {
        $n = 0;
        (function (int &$n): void {
            $this->x = 1;
        })($n);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class InPlainClosure
{
    private ?int $x = null;

    private function assigns(): void
    {
        (function (): void {
            $this->x = 1;
        })();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class DynamicName
{
    private ?int $x = null;

    private function name(): string
    {
        return $_GET['name'];
    }

    private function assigns(): void
    {
        $name = $this->name();
        $this->$name = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class QuotedName
{
    private ?int $x = null;

    private function assigns(): void
    {
        $this->{'x'} = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class KnownName
{
    private ?int $x = null;

    private function assigns(): void
    {
        $name = 'x';
        $this->$name = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Destructures
{
    private ?int $x = null;

    private function assigns(): void
    {
        ['a' => $this->x] = ['a' => 1];
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Loops
{
    private ?int $x = null;

    private function assigns(): void
    {
        foreach ([1, 2] as $this->x) {
        }
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Counts
{
    private ?int $x = null;

    private function assigns(): void
    {
        $this->x = 1;
        $this->x++;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Coalesces
{
    private ?int $x = null;

    private function assigns(): void
    {
        $this->x ??= 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Lends
{
    private ?int $x = null;

    private function assigns(): void
    {
        fills($this->x);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class LendsOwn
{
    private ?int $x = null;

    private function fill(?int &$into): void
    {
        $into = 1;
    }

    private function assigns(): void
    {
        $this->fill($this->x);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class LendsBuiltin
{
    private ?int $x = null;

    /** @var array<string> */
    private array $list = [];

    private function assigns(): void
    {
        preg_match('/a/', 'a', $this->list);
    }

    public function call(): mixed
    {
        $this->list = [];
        $this->assigns();

        return $this->list;
    }
}

final class Refers
{
    private ?int $x = null;

    private function assigns(): void
    {
        $x = &$this->x;
        $x = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Forgets
{
    private ?int $x = null;

    /** @var array<string> */
    private array $list = [];

    private function assigns(): void
    {
        unset($this->list[0]);
    }

    public function call(): mixed
    {
        $this->list = ['a'];
        $this->assigns();

        return $this->list;
    }
}

final class Includes
{
    private ?int $x = null;

    private function name(): string
    {
        return $_GET['name'];
    }

    private function assigns(): void
    {
        include $this->name();
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Evaluates
{
    private ?int $x = null;

    private function name(): string
    {
        return $_GET['name'];
    }

    private function assigns(): void
    {
        eval($this->name());
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class HandsOn
{
    private ?int $x = null;

    private function takes(self $on): void
    {
        $on->x = 1;
    }

    private function assigns(): void
    {
        $this->takes($this);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Lets
{
    public ?int $x = null;

    private function assigns(): void
    {
        writes($this);
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Asserts
{
    private ?int $x = null;

    private function assigns(): void
    {
        sure($this->x);
    }

    public function call(): mixed
    {
        $this->x = 2;
        $this->assigns();

        return $this->x;
    }
}

final class MayThrow
{
    private ?int $x = null;

    private function name(): string
    {
        return $_GET['name'];
    }

    private function assigns(): void
    {
        if ($this->name() === '') {
            throw new \LogicException();
        }
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Returns
{
    private ?int $x = null;

    private function name(): string
    {
        return $_GET['name'];
    }

    private function assigns(): void
    {
        if ($this->name() === '') {
            return;
        }
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class InTrait
{
    use Assigns;

    private ?int $x = null;

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Hooked
{
    private ?int $x = null {
        set(?int $value) {
            $this->x = $value;
        }
    }

    private function assigns(): void
    {
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class SelfOut
{
    private ?int $x = null;

    /** @phpstan-self-out self */
    private function assigns(): void
    {
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->x = null;
        $this->assigns();

        return $this->x;
    }
}

final class Offset
{
    private ?int $x = null;

    /** @var array<string> */
    private array $list = [];

    private function assigns(): void
    {
        $this->list[] = 'a';
    }

    public function call(): mixed
    {
        $this->list = [];
        $this->assigns();

        return $this->list;
    }
}

final class Reads
{
    private ?int $x = null;

    private function assigns(): void
    {
        $x = $this->x;
    }

    public function call(): mixed
    {
        $this->x = 2;
        $this->assigns();

        return $this->x;
    }
}

abstract class Cleared
{
    public function clear(): void
    {
    }
}

final class AssignsAnother extends Cleared
{
    private int|string|null $x = 0;

    private function copies(): self
    {
        $another = new self();
        $another->x = null;

        return $another;
    }

    public function clear(): void
    {
        $this->copies();
        $this->x = 'cleared';
    }

    private function fill(): void
    {
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->copies();
        $this->fill();

        return $this->x;
    }
}

final class AssignsBoth extends Cleared
{
    private int|string|null $x = 0;

    public function clear(): void
    {
        $another = new self();
        $another->x = null;
        $this->x = 'cleared';
    }

    private function fill(): void
    {
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->clear();
        $this->fill();

        return $this->x;
    }
}

final class ClearsAnother extends Cleared
{
    private int|string|null $x = 0;

    public function clear(): void
    {
        $another = new self();
        $another->x = null;
    }

    private function fill(): void
    {
        $this->x = 1;
    }

    public function call(): mixed
    {
        $this->clear();
        $this->fill();

        return $this->x;
    }
}
