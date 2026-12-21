<?php

namespace Inspect\GenericStatic;

/**
 * @template T
 */
class Box
{
    /** @return static */
    public function copy(): static
    {
        return new static();
    }

    public function maker(): void
    {
        $f = function (): static {
            return $this;
        };
        $probe = $f;
        $probe = $f();
        $probe = new static();
        $probe = $this;
    }
}
