<?php

namespace Members;

trait Shared
{
    private const FROM_TRAIT = 1;

    private function traitOwn(): int
    {
        return $this->calledByTrait() + self::FROM_TRAIT;
    }

    public function run(): int
    {
        return $this->traitOwn();
    }
}

#[\Attribute]
class Tag
{
    public function __construct(public int $value)
    {
    }
}

#[Tag(Uses::IN_CLASS_ATTRIBUTE)]
class Uses
{
    use Shared;

    private const IN_CLASS_ATTRIBUTE = 1;
    private const IN_DEFAULT = 2;
    private const IN_PARAM = 3;
    private const IN_CONST = 4;
    private const IN_ATTRIBUTE = 5;
    private const UNUSED = 6, ALSO_USED = 7;
    private const DOC_ONLY = 8;
    public const EXPOSED = self::IN_CONST;

    private int $held = self::IN_DEFAULT;

    private function __construct(private int $promoted = self::IN_PARAM)
    {
        $this->held = $promoted;
    }

    private function __clone()
    {
    }

    private function calledByTrait(): int
    {
        return 1;
    }

    private function unused(): void
    {
    }

    #[Tag(self::IN_ATTRIBUTE)]
    private function recursive(int $n): int
    {
        return $n > 0 ? $this->recursive($n - 1) : self::ALSO_USED;
    }

    private static function unusedStatic(): void
    {
    }

    private static function viaStatic(): int
    {
        return 1;
    }

    private function viaArray(): void
    {
    }

    private function viaCallable(): void
    {
    }

    private function viaStaticArray(): void
    {
    }

    private function VIACASE(): void
    {
    }

    private function onOther(): void
    {
    }

    private function named(): void
    {
    }

    /** @param self::DOC_ONLY $x */
    public function calls(Uses $other, Other $foreign, int $x): int
    {
        array_map([$this, 'viaArray'], []);
        array_map([self::class, 'viaStaticArray'], []);
        $f = $this->viaCallable(...);
        $f();
        $this->viacase();
        $other->onOther();
        $foreign->named();

        return static::viaStatic() + $this->held + $this->promoted;
    }

    public static function make(): self
    {
        return new self();
    }
}

class Other
{
    private const X = 1;

    public function named(): void
    {
    }

    public function constant(): int
    {
        return Another::X;
    }
}

class Another
{
    public const X = 1;
}

class Dynamic
{
    private const A = 1;

    private function one(): void
    {
    }

    public function call(string $name): mixed
    {
        $this->$name();

        return constant('self::A');
    }
}

class Known
{
    private function one(): void
    {
    }

    private function two(): void
    {
    }

    public function call(): void
    {
        $name = 'one';
        $this->$name();
    }
}

enum Suit
{
    case Hearts;

    private const WILD = self::Hearts;
    private const TAME = self::Hearts;

    public static function wild(): self
    {
        return self::WILD;
    }

    private function helper(): void
    {
    }
}
