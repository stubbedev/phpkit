<?php

namespace BuiltinInterfaces;

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

final class Counter implements \Countable
{
    public function __construct(private \Closure $call)
    {
    }

    public function count(): int
    {
        ($this->call)();
        return 1;
    }
}

class Listed extends \ArrayObject
{
    public ?\Closure $call = null;

    public function count(): int
    {
        ($this->call)();
        return 1;
    }
}

final class Texts implements \Stringable
{
    public function __construct(private \Closure $call)
    {
    }

    public function __toString(): string
    {
        ($this->call)();
        return 'a';
    }
}

final class Holder
{
    public int $n = 0;
}

final class Uses
{
    public int $n = 0;

    public function method(\Countable $countable): void
    {
        $this->n = 5;
        $countable->count();
        show($this->n === 5);
    }

    public function open(\ArrayObject $listed): void
    {
        $this->n = 5;
        $listed->count();
        show($this->n === 5);
    }

    public function closed(\ArrayObject $listed): void
    {
        $this->n = 5;
        $listed->getFlags();
        show($this->n === 5);
    }

    public function text(\Stringable $text): void
    {
        $this->n = 5;
        $text->__toString();
        show($this->n === 5);
    }

    public function counted(\Countable $countable): void
    {
        $this->n = 5;
        count($countable);
        show($this->n === 5);
    }

    public function exact(\DateTimeZone $zone): void
    {
        $this->n = 5;
        $zone->getName();
        show($this->n === 5);
    }
}

function method(Holder $holder, \Countable $countable): void
{
    $holder->n = 5;
    $countable->count();
    show($holder->n === 5);
}

interface Failure extends \Throwable
{
}

enum Suit: string
{
    case Hearts = 'h';
}

function made(Holder $holder): void
{
    $listed = new \ArrayObject([1]);
    $holder->n = 5;
    $listed->count();
    show($holder->n === 5);
}

function closed(Holder $holder, \Throwable $thrown, Failure $failure, \DateTimeInterface $time, \BackedEnum $case, Suit $suit): void
{
    $holder->n = 5;
    $thrown->getMessage();
    show($holder->n === 5);
    $failure->getMessage();
    show($holder->n === 5);
    $time->getTimestamp();
    show($holder->n === 5);
    $case::cases();
    show($holder->n === 5);
    $suit::from('h');
    show($holder->n === 5);
    $thrown->__toString();
    show($holder->n === 5);
}

$uses = new Uses();
$zero = function () use ($uses): void {
    $uses->n = 0;
};
$listed = new Listed();
$listed->call = $zero;
$uses->method(new Counter($zero));
$uses->open($listed);
$uses->closed($listed);
$uses->text(new Texts($zero));
$uses->counted(new Counter($zero));
$uses->exact(new \DateTimeZone('UTC'));
$holder = new Holder();
method($holder, new Counter(function () use ($holder): void {
    $holder->n = 0;
}));
made($holder);
closed(
    $holder,
    new class($holder) extends \Exception {
        public function __construct(private Holder $holder)
        {
            parent::__construct('a');
        }

        public function __toString(): string
        {
            $this->holder->n = 0;
            return 'a';
        }
    },
    new class('a') extends \Exception implements Failure {
    },
    new \DateTimeImmutable(),
    Suit::Hearts,
    Suit::Hearts,
);
