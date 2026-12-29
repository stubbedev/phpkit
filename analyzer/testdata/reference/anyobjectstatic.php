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
