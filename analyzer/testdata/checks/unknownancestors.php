<?php
namespace UnknownAncestors;
interface Shape { function area(): float; }
class Square extends Missing implements Shape { #[\Override] function area(): float { return 1.0; } #[\Override] function name(): string { return ''; } }
class Circle extends Missing implements Shape {}
class Dot extends Circle {}
class Line { use Absent; #[\Override] function length(): int { return 1; } }
class Arc implements Unheard { #[\Override] function angle(): int { return 1; } }
class Bow implements Shape, Unheard {}
class Known { #[\Override] function f(): int { return 1; } }
