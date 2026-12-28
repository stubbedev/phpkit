<?php

declare(strict_types=1);

namespace FirstWrites;

final class First
{
    public int $n = 0;
    public mixed $open;
    public object $held;

    public function __construct(object $held)
    {
        $this->n = 1;
        $this->held = $held;
        $this->open = null;
        if ($this->n !== 1) {
            throw new \LogicException();
        }
    }
}

final class Second
{
    public int $n = 0;
    public object $held;

    public function __construct(object $held)
    {
        $this->held = $held;
        $this->n = 1;
        $this->held = new \stdClass();
        if ($this->n !== 1) {
            throw new \LogicException();
        }
    }
}

final class Given
{
    public int $n = 0;
    public ?object $held = null;

    public function __construct(object $held)
    {
        $this->prepare();
        $this->n = 1;
        $this->held = $held;
        if ($this->n !== 1) {
            throw new \LogicException();
        }
    }

    private function prepare(): void
    {
        $this->held = new Leaves($this);
    }
}

final class Leaves
{
    public function __construct(private Given $of) {}

    public function __destruct()
    {
        $this->of->n = 9;
    }
}
