<?php

namespace ConstructorHelpers;

class Direct
{
    public readonly int $a;
    public readonly int $b;
    public readonly int $c;

    public function __construct()
    {
        $this->first();
        $this->shared();
    }

    private function first(): void
    {
        $this->a = 1;
        $this->second();
    }

    private function second(): void
    {
        $this->b = 2;
        $write = function (): void {
            $this->b = 3;
        };
        $write();
    }

    private function shared(): void
    {
        $this->c = 3;
    }

    public function again(): void
    {
        $this->shared();
    }
}

class Overridable
{
    public readonly int $a;
    public readonly int $b;

    public function __construct()
    {
        $this->open();
        $this->visible();
    }

    protected function open(): void
    {
        $this->a = 1;
    }

    public function visible(): void
    {
        $this->b = 1;
    }
}

final class Sealed
{
    public readonly int $a;

    public function __construct()
    {
        $this->init();
    }

    protected function init(): void
    {
        $this->a = 1;
    }
}

final class SealedChild extends \ArrayObject
{
    public readonly int $a;

    public function __construct()
    {
        parent::__construct();
        $this->init();
    }

    protected function init(): void
    {
        $this->a = 1;
    }
}

class Elsewhere
{
    public readonly int $lambda;
    public readonly int $callable;
    public readonly int $placeholder;
    public readonly int $other;
    public readonly int $cycle;

    public function __construct(self $sibling)
    {
        $run = function (): void {
            $this->inLambda();
        };
        $run();
        $this->named();
        \call_user_func([$this, 'named']);
        $this->first();
        $first = $this->first(...);
        $first();
        $this->onOther();
        $sibling->onOther();
    }

    private function inLambda(): void
    {
        $this->lambda = 1;
    }

    private function named(): void
    {
        $this->callable = 1;
    }

    private function first(): void
    {
        $this->placeholder = 1;
    }

    private function onOther(): void
    {
        $this->other = 1;
    }

    private function ping(): void
    {
        $this->cycle = 1;
        $this->pong();
    }

    private function pong(): void
    {
        $this->ping();
    }
}

class Dynamic
{
    public readonly int $a;

    public function __construct(string $method)
    {
        $this->init();
        $this->{$method}();
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

class Pair
{
    public readonly int $a;

    public function __construct(string $method)
    {
        $this->init();
        \var_dump([static::class, $method]);
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

trait Nothing
{
}

class UsesTrait
{
    use Nothing;

    public readonly int $a;

    public function __construct()
    {
        $this->init();
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

trait Initializes
{
    public readonly int $a;

    public function __construct()
    {
        $this->init();
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

class UsesInitializes
{
    use Initializes;
}

class Hooked
{
    public readonly int $a;

    public int $doubled {
        get => 2;
    }

    public function __construct()
    {
        $this->init();
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

class SelfCalls
{
    public readonly int $a;

    public function __construct()
    {
        self::init();
        static::init();
        SelfCalls::INIT();
    }

    private function init(): void
    {
        $this->a = 1;
    }
}

$anonymous = new class {
    public readonly int $a;

    public function __construct()
    {
        $this->init();
    }

    protected function init(): void
    {
        $this->a = 1;
    }
};
