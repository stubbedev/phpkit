<?php
namespace AnyObjectStatic;
function plain(object $o): mixed { return $o::bump(); }
/** @template T of object
 * @param T $o */
function template(object $o): mixed { return $o::bump(); }
/** @param class-string<object> $c */
function named(string $c): mixed { return $c::bump(); }
function property(object $o): mixed { return $o::$count; }
/** @param class-string $c */
function anyClass(string $c): mixed { return $c::bump(); }
function guarded(object $o): mixed { return method_exists($o, 'bump') ? $o::bump() : 0; }
function called(object $o): mixed { return is_callable([$o, 'bump']) ? $o::bump() : 0; }
function set(object $o): mixed { return $o::$count ?? 0; }
function tested(object $o): string { return $o::class; }
/** @template T of \DateTime
 * @param T $o */
function bounded(object $o): mixed { return $o::createFromFormat('Y', '2020'); }
interface Bumped { public static function bump(): int; }
/** @param class-string<object> $c */
function reflected(string $c): int {
    $r = new \ReflectionClass($c);
    return $r->implementsInterface(Bumped::class) ? $r->getName()::bump() : 0;
}
/** @param class-string<object> $c */
function unreflected(string $c): mixed {
    $r = new \ReflectionClass($c);
    return $r->implementsInterface(Bumped::class) ? 0 : $r->getName()::bump();
}
/** @param class-string<object> $c */
function reflectedText(string $c, string $interface): bool { return (new \ReflectionClass($c))->implementsInterface($interface); }
/** @param \ReflectionClass<object> $c
 * @param \ReflectionClass<Bumped> $interface
 * @return \ReflectionClass<object>|null */
function reflectedClass(\ReflectionClass $c, \ReflectionClass $interface): ?\ReflectionClass { return $c->implementsInterface($interface) ? $c : null; }
/** @param \ReflectionClass<\Exception> $c */
function reflectedException(\ReflectionClass $c, string $interface): string { return $c->implementsInterface($interface) ? $c->newInstance()->getMessage() : ''; }
/** @param \ReflectionClass<object> $c */
function takesClass(\ReflectionClass $c): string { return $c->getName(); }
/** @param \ReflectionClass<object> $c */
function reflectedAfter(\ReflectionClass $c): string {
    $found = $c->implementsInterface(Bumped::class) ? 1 : 0;
    return $found . takesClass($c);
}
