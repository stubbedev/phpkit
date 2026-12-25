<?php

namespace ConstructorDocs;

abstract class Documented
{
    /** @var array<string, mixed> */
    protected array $attributes = [];

    /** @param array<string, mixed> $attributes */
    public function __construct(array $attributes = [])
    {
        $this->attributes = $attributes;
    }

    /** @param array<string, mixed> $attributes */
    public function replace(array $attributes): void
    {
        $this->attributes = $attributes;
    }
}

final class PartlyDocumented extends Documented
{
    /** @param list<string> $names */
    public function __construct(array $names, array $attributes = [])
    {
        parent::__construct();
        $this->attributes = $attributes;
        echo implode('', $names);
    }
}

final class Undocumented extends Documented
{
    public function __construct(array $attributes = [])
    {
        parent::__construct();
        $this->attributes = $attributes;
    }

    public function replace(array $attributes): void
    {
        $this->attributes = $attributes;
    }
}

interface Contract
{
    /** @param array<string, mixed> $attributes */
    public function __construct(array $attributes);
}

final class Implementing implements Contract
{
    /** @var array<string, mixed> */
    protected array $attributes = [];

    public function __construct(array $attributes = [])
    {
        $this->attributes = $attributes;
    }
}

abstract class Demanding
{
    /** @var array<string, mixed> */
    protected array $attributes = [];

    /** @param array<string, mixed> $attributes */
    abstract public function __construct(array $attributes = []);
}

final class Supplying extends Demanding
{
    public function __construct(array $attributes = [])
    {
        $this->attributes = $attributes;
    }
}

/** @psalm-consistent-constructor */
class Consistent
{
    /** @var array<string, mixed> */
    protected array $attributes = [];

    /** @param array<string, mixed> $attributes */
    public function __construct(array $attributes = [])
    {
        $this->attributes = $attributes;
    }
}

final class Following extends Consistent
{
    public function __construct(array $attributes = [])
    {
        parent::__construct();
        $this->attributes = $attributes;
    }
}
