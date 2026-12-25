<?php

namespace AliasedTraits;

interface Shape
{
    public function area(): int;
}

class_alias(Shape::class, 'AliasedTraits\Form');

trait Named
{
    /** @return array{class-string, class-string} */
    public function names(): array
    {
        return [self::class, static::class];
    }

    public function wrong(): int
    {
        return 'one';
    }
}

class_alias(Named::class, 'AliasedTraits\Labelled');

trait Deeper
{
    use Labelled;
}

class_alias(Deeper::class, 'AliasedTraits\Lower');

class Original
{
    use Lower;

    public static function kind(): string
    {
        return static::class;
    }
}

class_alias(Original::class, 'AliasedTraits\Renamed');

final class Square implements Form
{
    public function area(): int
    {
        return 1;
    }
}

class_alias(Square::class, 'AliasedTraits\Quad');

/** @param class-string<Renamed> $class */
function named(string $class): Original
{
    return new $class();
}

/** @return array<mixed> */
function reflected(Quad $quad, Square $square): array
{
    return [
        $quad::class, get_class($square), $quad::class === Square::class, $square::class === Quad::class, get_class($quad) === 'AliasedTraits\Square',
        (new \ReflectionClass(Quad::class))->getName(), (new \ReflectionClass(Renamed::class))->name, (new \ReflectionObject(new Renamed()))->getName(),
        Renamed::kind(), [Renamed::class, 'kind'](), named(Original::class), named(Renamed::class), $square instanceof Form, $quad instanceof Shape,
    ];
}

reflected(new Square(), new Quad());
(new Renamed())->names();
