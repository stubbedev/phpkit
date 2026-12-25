<?php

namespace App\DynamicProperties;

final class Bag
{
    public int $a = 1;

    public function own(string $name): mixed
    {
        $known = 'a';

        return [$this->$known, $this->$name];
    }
}

class Freer extends \stdClass {}

/** @param literal-string $literal */
function literalNames(Bag $bag, string $literal): void
{
    $known = 'a';
    echo $bag->$known;
    echo $bag->{'a'};
    print_r($bag->$literal);
    print_r($bag->{'a' . $literal});
    print_r($bag->{"a$literal"});
    foreach (['a'] as $name) {
        echo $bag->$name;
    }
    $bag->$known = 2;
    if (isset($bag->$literal)) {
        unset($bag->$literal);
    }
}

function freeProperties(\stdClass $free, Freer $freer, \SimpleXMLElement $xml, \stdClass|Bag $either, string $name): void
{
    print_r($free->$name);
    print_r($freer->$name);
    print_r($xml->$name);
    print_r($either->$name);
    $free->$name = 2;
    $free->$name[] = 2;
    [$free->$name] = [1];
    unset($free->$name);
}

/**
 * @template T of \stdClass
 * @param T $free
 */
function freeTemplates(\stdClass $free, string $name): void
{
    print_r($free->$name);
}

/** @param class-string $class */
function reported(Bag $bag, ?Bag $maybe, object $any, \ArrayIterator $access, string $name, string $class, int $number): void
{
    print_r($bag->$name);
    print_r($bag->$class);
    print_r($bag->{$number});
    print_r($maybe?->$name);
    print_r($any->$name);
    print_r($access->$name);
    $bag->$name = 2;
    [$bag->$name] = [1];
    unset($bag->$name);
    print_r($bag->$name ?? 1);
}
