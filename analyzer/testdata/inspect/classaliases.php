<?php

namespace ClassAliases;

class Original
{
    public const string NAMED = Renamed::class;

    public function __construct(public int $value = 1) {}

    /** @return array{class-string, class-string} */
    public static function names(): array
    {
        return [self::class, static::class];
    }
}

class_alias(Original::class, 'ClassAliases\Renamed');
class_alias(Renamed::class, 'ClassAliases\RenamedTwice');

final class Child extends Renamed
{
    /** @return array{string, string, string, string} */
    public function parents(): array
    {
        $arrow = fn(): string => parent::class;
        $closure = function (): string {
            return parent::class;
        };
        return [parent::class, $arrow(), $closure(), parent::NAMED];
    }
}

enum Suit
{
    case Hearts;
    case Spades;
}

class_alias(Suit::class, 'ClassAliases\Colour');

class Failure extends \RuntimeException {}

class_alias(Failure::class, 'ClassAliases\Fault');

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public mixed $value) {}
}

class_alias(Box::class, 'ClassAliases\Crate');

/** @return array<mixed> */
function names(): array
{
    return [
        Original::class, Renamed::class, RenamedTwice::class, \ClassAliases\rENAMED::class, (new Renamed())::class, get_class(new RenamedTwice()),
        Original::NAMED, Renamed::NAMED, Renamed::names(), Child::names(), (new Child())->parents(), get_parent_class(new Child()),
    ];
}

/** @return array<mixed> */
function compared(): array
{
    $class = Renamed::class;
    $object = new $class();
    $child = new Child();
    return [
        Renamed::class === Original::class, $object::class === Renamed::class, $object::class === Original::class,
        $object instanceof Renamed, $object instanceof Original, $object instanceof $class, $child instanceof RenamedTwice, $child instanceof Renamed,
        is_a($object, Renamed::class), is_a(Renamed::class, Original::class, true), is_subclass_of($child, Renamed::class), is_subclass_of($object, Renamed::class),
        [Renamed::class => 1, Original::class => 2],
        match (Renamed::class) {
            'ClassAliases\Original' => 1,
            'ClassAliases\Renamed' => 2,
            default => 3,
        },
    ];
}

/** @return array<mixed> */
function given(Renamed $renamed, Original $original, ?object $object): array
{
    $either = $object ?? $renamed;
    if ($object instanceof Renamed) {
        $object = [$object->value, $object instanceof Original, $object::class];
    }
    return [$renamed instanceof Original, $original instanceof Renamed, $renamed->value, $renamed::class, $either, $object];
}

given(new Renamed(), new RenamedTwice(), new Child());
given(new Child(), new Original(), null);

function suited(Colour $colour, Suit $suit): string
{
    $held = match ($colour) {
        Suit::Hearts => 'hearts',
        Colour::Spades => 'spades',
    };
    if ($suit === Colour::Hearts) {
        return $held;
    }
    return $held . $suit->name;
}

suited(Suit::Hearts, Colour::Spades);
suited(Colour::Spades, Suit::Hearts);

function caught(bool $first): string
{
    try {
        throw $first ? new Fault('a') : new Failure('b');
    } catch (Fault $fault) {
        return $fault::class;
    }
}

caught(true);
caught(false);

/**
 * @param Crate<int> $crate
 * @param Box<string> $box
 * @return array<mixed>
 */
function boxed(Crate $crate, Box $box): array
{
    return [$crate->value, $box->value, new Crate(1.5), $crate instanceof Box, $box instanceof Crate];
}

boxed(new Box(1), new Crate('a'));
