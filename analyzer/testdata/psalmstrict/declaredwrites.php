<?php

namespace App\DeclaredWrites;

trait Clears
{
    public ?string $kept = null;

    protected function clear(): void
    {
        $this->kept = null;
    }

    protected function clearInherited(): void
    {
        parent::reset();
    }
}

class Base
{
    protected ?string $inherited = null;

    protected function reset(): void
    {
        $this->inherited = null;
    }

    protected function show(): void
    {
        echo 'shown';
    }
}

/** @psalm-consistent-constructor */
class Holder extends Base
{
    use Clears;

    public static ?string $shared = null;
    public ?string $name = null;
    public ?Holder $next = null;
    /** @var array{first?: int} */
    public array $options = [];

    public function overridable(): void
    {
        echo 'nothing';
    }

    public function forget(): void
    {
        $this->name = null;
    }

    public function forgetThrough(): void
    {
        $this->forget();
    }

    public function handOut(): void
    {
        echo \spl_object_id($this);
    }

    public function forgetItem(): void
    {
        unset($this->options['first']);
    }

    public static function forgetShared(): void
    {
        self::$shared = null;
    }

    public static function speak(): void
    {
        echo 'spoken';
    }

    public function keptByAnotherMethod(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->overridable();

        return \strlen($this->name);
    }

    public function keptWhenHandedOut(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->handOut();

        return \strlen($this->name);
    }

    public function writtenByTheMethod(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->forget();

        return \strlen($this->name);
    }

    public function writtenByWhatItCalls(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $this->forgetThrough();

        return \strlen($this->name);
    }

    public function keptByAnInheritedMethod(): int
    {
        if ($this->inherited === null) {
            return 0;
        }
        $this->show();

        return \strlen($this->inherited);
    }

    public function writtenByAnInheritedMethod(): int
    {
        if ($this->inherited === null) {
            return 0;
        }
        $this->reset();

        return \strlen($this->inherited);
    }

    public function writtenByTheParent(): int
    {
        if ($this->inherited === null) {
            return 0;
        }
        parent::reset();

        return \strlen($this->inherited);
    }

    public function writtenByATrait(): int
    {
        if ($this->kept === null) {
            return 0;
        }
        $this->clear();

        return \strlen($this->kept);
    }

    public function writtenByTheParentOfATrait(): int
    {
        if ($this->inherited === null) {
            return 0;
        }
        $this->clearInherited();

        return \strlen($this->inherited);
    }

    public function keptItem(): int
    {
        if (!isset($this->options['first'])) {
            return 0;
        }
        $this->overridable();

        return $this->options['first'];
    }

    public function writtenItem(): int
    {
        if (!isset($this->options['first'])) {
            return 0;
        }
        $this->forgetItem();

        return $this->options['first'];
    }

    public function keptStaticProperty(): int
    {
        if (self::$shared === null) {
            return 0;
        }
        $this->overridable();
        self::speak();

        return \strlen(self::$shared);
    }

    public function writtenStaticProperty(): int
    {
        if (self::$shared === null) {
            return 0;
        }
        self::forgetShared();

        return \strlen(self::$shared);
    }

    public function keptOfAnother(Holder $other): int
    {
        if ($other->name === null) {
            return 0;
        }
        $other->overridable();
        $this->forget();

        return \strlen($other->name);
    }

    public function writtenOfAnother(Holder $other): int
    {
        if ($other->name === null) {
            return 0;
        }
        $other->forget();

        return \strlen($other->name);
    }

    public function keptBelowAnother(): int
    {
        if ($this->next === null || $this->next->name === null) {
            return 0;
        }
        $this->overridable();

        return \strlen($this->next->name);
    }

    public function keptInALoop(): int
    {
        $length = 0;
        if ($this->name !== null) {
            foreach ([1, 2] as $_) {
                $length += \strlen($this->name);
                $this->overridable();
            }
        }

        return $length;
    }

    /** @return \Generator<int, string> */
    public function readsBetweenYields(): \Generator
    {
        $this->name = 'open';
        while ($this->name === 'open') {
            yield 'a';
            $this->overridable();
        }
    }
}

class Emptied extends Holder
{
    #[\Override]
    public function overridable(): void
    {
        $this->name = null;
    }
}

final class Told
{
    public function __construct(private ?\Countable $listener = null)
    {
    }

    private function show(string $text): void
    {
        echo $text;
    }

    public function told(string $text): void
    {
        if ($this->listener !== null) {
            $context = ['text' => $text];
        }
        $this->show($text);
        if ($this->listener !== null) {
            echo \count($context);
        }
    }

    public function toldAtOnce(string $text): void
    {
        if ($this->listener !== null) {
            $context = ['text' => $text];
        }
        if ($this->listener !== null) {
            echo \count($context);
        }
    }
}
