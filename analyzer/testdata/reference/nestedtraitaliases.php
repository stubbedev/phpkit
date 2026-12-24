<?php
namespace Nestedtraitaliases;

trait Inner
{
    /** @param array $parameters */
    public function __call(string $method, $parameters): mixed { return null; }
}

trait Outer
{
    use Inner {
        __call as innerCall;
    }

    /** @param array<mixed> $parameters */
    public function __call(string $method, $parameters): mixed { return $this->innerCall($method, $parameters); }
}

class Uses
{
    use Outer;
}

class Direct
{
    use Inner {
        __call as innerCall;
    }

    /** @param array<mixed> $parameters */
    public function __call(string $method, $parameters): mixed { return $this->innerCall($method, $parameters); }
}
