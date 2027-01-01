<?php

namespace Answering;

abstract class Form
{
    protected ?string $mark = null;
    protected ?Form $next = null;
    protected array $seen = [/* seen */];

    public function __get($name)
    {
        /* formget */
        return $this->$name;
    }

    public function __set($name, $value): void
    {
        /* formset */
        $this->$name = $value;
    }

    public function marks(): static
    {
        /* marks */
        $this->mark();

        return $this;
    }

    protected function mark(): static
    {
        /* mark */
        return $this;
    }

    protected function unmarked(): void
    {
        $this->mark = null;
    }
}
