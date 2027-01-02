<?php
namespace Loose\Narrowedcallables;
class Shape {}
class Circle extends Shape {}
class Text {}
/** @param callable(Shape): int $of */
function each(callable $of): void {}
function narrowed(): void {
    each(function (Circle $c): int { return 1; });
    each(fn (Text $t): int => 1);
}
