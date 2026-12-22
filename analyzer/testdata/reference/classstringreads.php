<?php
namespace Classstringreads;
use function PHPStan\dumpType;
/** @param class-string $class */
function f(string $class): void {
  dumpType(class_parents($class));
  dumpType(key(class_implements($class)));
  dumpType(key(class_parents($class)));
  dumpType(key(class_implements($class)) ?: 'class');
  $x = (get_parent_class($class) ?: key(class_implements($class)) ?: 'class') . '@anonymous';
  $y = key(class_implements($class)) . '@anonymous';
}
