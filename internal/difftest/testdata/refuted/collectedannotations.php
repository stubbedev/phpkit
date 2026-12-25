<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

/**
 * @method string named(int $a) Says what it does.
 * @method static named2()
 * @method static ?array kept(array $a = [])
 * @method untyped()
 */
interface AnnotatedContract {}

/** @method int|string added() */
abstract class AnnotatedBase implements AnnotatedContract {}

final class AnnotatedChild extends AnnotatedBase {}

$loader = new DebugClassLoader(static function (): void {});
$check = new \ReflectionMethod($loader, 'checkClass');
set_error_handler(static fn(): bool => true);
foreach ([AnnotatedContract::class, AnnotatedBase::class, AnnotatedChild::class] as $class) {
    $check->invoke($loader, $class);
}
restore_error_handler();

$held = new \ReflectionProperty(DebugClassLoader::class, 'method');
$rows = array_merge(...array_values($held->getValue()));

return $held->isPrivate() && count($rows) > 4 && array_filter(
    $rows,
    static fn(array $row): bool => is_string($row[0]) && is_bool($row[1]) && is_string($row[2]) && is_string($row[3]) && ($row[4] === null || is_string($row[4])),
) === $rows;
