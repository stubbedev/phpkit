<?php

namespace Inspect\ClassExpr;

final class Widget
{
    public const SIZE = 3;

    public static int $count = 0;

    public static function make(): static
    {
        return new static();
    }
}

/**
 * @param class-string<Widget> $class
 */
function classes(Widget $widget, string $class, string $name, mixed $any): void
{
    $literal = Widget::class;
    $fromObject = new $widget();
    $fromClassString = new $class();
    $fromLiteral = new $literal();
    $constOnObject = $widget::SIZE;
    $constOnClassString = $class::SIZE;
    $propertyOnObject = $widget::$count;
    $propertyOnClassString = $class::$count;
    $made = $literal::make();
    if (class_exists($name)) {
        $guessed = new $name();
    }
    if ($any instanceof $widget) {
        $narrowedByObject = $any;
    }
    if ($any instanceof $literal) {
        $narrowedByLiteral = $any;
    } else {
        $notLiteral = $any;
    }
    if ($any instanceof Widget) {
        $narrowedByName = $any;
    } else {
        $notNamed = $any;
    }
}

final class Gadget
{
}

/**
 * @param class-string<Widget> $class
 */
function members(Widget $widget, string $class, Gadget $gadget): void
{
    echo $widget::MISSING;
    echo $class::MISSING;
    echo $widget::$missing;
    echo $class::$missing;
    if ($gadget instanceof $widget) {
        echo 'never';
    }
}
