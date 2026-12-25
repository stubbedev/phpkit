<?php
namespace Features\Clonedproperties;

interface A {}
interface B extends A { public function only(): int; }
class Replaced
{
    public function __construct(private readonly A $a)
    {
        if (!$this->a instanceof B) {
            throw new \Exception();
        }
    }

    public function with(A $a): static
    {
        return clone($this, ['a' => $a]);
    }

    public function only(): int
    {
        return $this->a->only();
    }
}
class Copied
{
    public function __construct(private readonly A $a)
    {
        if (!$this->a instanceof B) {
            throw new \Exception();
        }
    }

    public function copy(): static
    {
        return clone($this);
    }

    public function only(): int
    {
        return $this->a->only();
    }
}
