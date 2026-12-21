<?php
namespace Illuminate\Container;

class Container implements \ArrayAccess, \Illuminate\Contracts\Container\Container
{
    public function make($abstract, array $parameters = [])
    {
    }

    public function makeWith($abstract, array $parameters = [])
    {
    }

    public function bind(string $abstract, \Closure|string|null $concrete = null, bool $shared = false): void
    {
    }

    public function singleton(string $abstract, \Closure|string|null $concrete = null): void
    {
    }

    public function extend(string $abstract, \Closure $closure): void
    {
    }

    public function instance(string $abstract, mixed $instance): mixed
    {
        return $instance;
    }

    public function offsetExists($key): bool
    {
        return true;
    }

    public function offsetGet($key): mixed
    {
        return $this->make($key);
    }

    public function offsetSet($key, $value): void
    {
    }

    public function offsetUnset($key): void
    {
    }
}
