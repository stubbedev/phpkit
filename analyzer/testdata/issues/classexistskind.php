<?php

namespace ClassExistsKind;

interface Shape {}
trait Mixin {}

final class Mixer { use Mixin; }
enum Suit { case Hearts; }
final class Square implements Shape {}

function probe(): void
{
    if (class_exists('Countable')) { echo 1; }
    if (class_exists(Shape::class)) { echo 2; }
    if (class_exists(Mixin::class)) { echo 3; }
    if (class_exists(Suit::class)) { echo 4; }
    if (class_exists(Square::class)) { echo 5; }
    if (interface_exists(Square::class)) { echo 6; }
    if (interface_exists(Shape::class)) { echo 7; }
    if (trait_exists(Square::class)) { echo 8; }
    if (trait_exists(Mixin::class)) { echo 9; }
    if (enum_exists(Square::class)) { echo 10; }
    if (enum_exists(Suit::class)) { echo 11; }
    if (class_exists('stdClass', false)) { echo 12; }
    if (class_exists('ArrayAccess', false)) { echo 13; }
    if (class_exists('NoSuchClassAnywhere')) { echo 14; }
    if (interface_exists(Suit::class)) { echo 15; }
    if (enum_exists(Shape::class)) { echo 16; }
    if (class_exists('\\Countable')) { echo 17; }
    $both = rand(0, 1) === 1 ? 'Countable' : 'ArrayAccess';
    if (class_exists($both)) { echo 18; }
    $either = rand(0, 1) === 1 ? 'Countable' : 'stdClass';
    if (class_exists($either)) { echo 19; }
    if (!interface_exists(Square::class)) { echo 20; }
    $known = interface_exists(Square::class) ? 21 : 22;
    echo $known;
}
