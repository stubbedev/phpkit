<?php

namespace Bodies;

class Base
{
    public function __construct(protected $first, protected $second)
    {
    }

    public function boot($value): void
    {
    }
}

class Child extends Base
{
    private $own;

    public function __construct($first, $second, $own)
    {
        parent::__construct($first, $second);
        $this->own = $own;
    }

    public function booted($value): void
    {
        Base::boot($value);
        parent::boot($value);
    }

    public function changed($value): void
    {
        $value = 1;
        parent::boot($value);
    }

    public function named($first): void
    {
        parent::__construct(second: $first, first: 1);
        self::helper($first);
        static::helper($first);
    }

    public static function helper($value): void
    {
    }
}
