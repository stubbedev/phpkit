<?php

namespace ObjectShapeAcceptance;

class Holder
{
    /** @var object{n: int} */
    public object $number;
    /** @var object{names: list<string>} */
    public object $names;
    /** @var object{inner: object{on: bool}} */
    public object $nested;
    /** @var object{n?: int} */
    public object $optional;
    /** @var object{n: int, name: string|null} */
    public object $pair;

    public function anonymous(): void
    {
        $this->number = new class () {
            public int $n = 1;
            public string $more = '';
        };
        $this->number = new class () {
            /** @var mixed */
            public $n = 1;
        };
        $this->pair = new class () {
            /** @var mixed */
            public $n;
            public string $name = '';
        };
        $this->pair = new class () {
            public $n = 1;
            public ?string $name = null;
        };
        $this->optional = new class () {
        };
        $this->nested = new class () {
            public \stdClass $inner;
        };
    }

    public function anonymousMaybe(): void
    {
        $this->number = new class () {
            public int|string $n = 1;
        };
        $this->number = new class () {
            public ?int $n = 1;
        };
        $this->names = new class () {
            /** @var string[] */
            public array $names = [];
        };
        $this->nested = new class () {
            public object $inner;
        };
        $this->nested = new class () {
            public Holder $inner;
        };
    }

    public function anonymousNever(): void
    {
        $this->number = new class () {
            public string|bool $n = '';
        };
        $this->number = new class () {
            protected int $n = 1;
        };
        $this->number = new class () {
            public static int $n = 1;
        };
        $this->number = new class () {
        };
        $this->names = new class () {
            /** @var array<int> */
            public array $names = [];
        };
        $this->optional = new class () {
            public string $n = '';
        };
    }

    public function named(\stdClass $standard, Dynamic $dynamic, Magic $magic, Plain $plain, Closed $closed, Statics $statics, object $any): void
    {
        $this->number = $standard;
        $this->number = $dynamic;
        $this->number = $magic;
        $this->number = $plain;
        $this->number = $any;
        $this->number = $closed;
        $this->number = $statics;
        $this->number = (object) ['n' => 1];
        $this->number = (object) ['n' => ''];
    }

    /**
     * @param object{n: int, more: string} $wider
     * @param object{n: int|string} $either
     * @param object{n?: int} $optional
     * @param object{n: string} $text
     * @param object{more: int} $other
     */
    public function shapes(object $wider, object $either, object $optional, object $text, object $other): void
    {
        $this->number = $wider;
        $this->number = $either;
        $this->number = $optional;
        $this->number = $text;
        $this->number = $other;
    }
}

#[\AllowDynamicProperties]
class Dynamic
{
}

class Magic
{
    public function __get(string $name): mixed
    {
        return 1;
    }
}

class Plain
{
}

final class Closed
{
}

class Statics
{
    public static int $n = 1;
}
