<?php

namespace App\Anonymous;

interface Greeter
{
    public function greet(string $name): string;
}

abstract class Base
{
    public function __construct(protected int $count)
    {
    }

    abstract public function total(): int;
}

function takesString(string $value): void
{
    echo $value;
}

function issues(): void
{
    $greeter = new class implements Greeter {
        public function greet(string $name): string
        {
            return $name;
        }

        public function twice(): int
        {
            return strlen($this->greet(1));
        }
    };
    takesString($greeter->twice());
    $greeter->missing();
    $counter = new class ('three') extends Base {
        public function total(): int
        {
            return $this->count;
        }
    };
    takesString($counter->total());
    new class extends Base {
        public function total(): int
        {
            return 0;
        }
    };
}

function clean(): Greeter
{
    $counter = new class (3) extends Base {
        public function total(): int
        {
            return $this->count + 1;
        }
    };
    echo $counter->total() + 1;
    return new class implements Greeter {
        public function greet(string $name): string
        {
            return strtoupper($name);
        }
    };
}

function constructorless(): object
{
    return new class (1) {
    };
}

$narrow = new class {
    public function value(): ?int
    {
        return 1;
    }
};
