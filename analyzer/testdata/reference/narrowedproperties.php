<?php

namespace Reference\NarrowedProperties;

/** @template T */
abstract class Base
{
    /** @var array<string, mixed>|object */
    protected $config = [];

    /** @var iterable<int> */
    protected $list = [];

    /** @var int|string */
    protected $either = 1;

    /** @var string */
    protected $text = '';

    /** @var array<string, T> */
    protected $held = [];

    /** @var int|string */
    protected int|string $union = 1;

    /** @var mixed */
    protected $mixed = 1;

    protected ?int $native = null;

    /** @var list<int> */
    protected $same = [];

    /** @var list<int> */
    protected $undocumented = [];
}

/** @extends Base<int> */
final class Child extends Base
{
    /** @var object{debugger: ?bool, lazy: bool}|array{} */
    protected $config = [];

    /** @var list<int> */
    protected $list = [];

    /** @var int */
    protected $either = 1;

    /** @var int */
    protected $text = 1;

    /** @var array<string, int> */
    protected $held = [];

    /** @var int */
    protected int|string $union = 1;

    /** @var int */
    protected $mixed = 1;

    /** @var positive-int|null */
    protected ?int $native = null;

    /** @var list<int> */
    protected $same = [];

    protected $undocumented = [];
}
