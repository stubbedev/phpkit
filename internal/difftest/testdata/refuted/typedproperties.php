<?php

$held = static function (string $class, string $property, string $type, mixed $refused): bool {
    $reflected = new ReflectionProperty($class, $property);
    $object = (new ReflectionClass(match ($class) {
        Symfony\Component\String\AbstractString::class => Symfony\Component\String\UnicodeString::class,
        Symfony\Component\CssSelector\Node\AbstractNode::class => Symfony\Component\CssSelector\Node\ElementNode::class,
        default => $class,
    }))->newInstanceWithoutConstructor();
    try {
        $reflected->setValue($object, $refused);
    } catch (TypeError) {
        return (string) $reflected->getType() === $type;
    }

    return (string) $reflected->getType() === $type && get_debug_type($reflected->getValue($object)) === $type;
};

return $held(Symfony\Component\String\AbstractString::class, 'string', 'string', null)
    && $held(Symfony\Component\String\AbstractString::class, 'string', 'string', false)
    && $held(Symfony\Component\CssSelector\Node\AbstractNode::class, 'nodeName', 'string', null)
    && $held(Symfony\Component\Process\Process::class, 'incrementalOutputOffset', 'int', false)
    && $held(Symfony\Component\Process\Process::class, 'incrementalErrorOutputOffset', 'int', false)
    && $held(Symfony\Component\Console\Command\Command::class, 'aliases', 'array', null)
    && $held(PhpParser\Node\InterpolatedStringPart::class, 'value', 'string', null);
