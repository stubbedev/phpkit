<?php
namespace Unresolved;

const KNOWN = 1;
const VIA = \Other\Klass::X;
class NoText {}
class Text { public function __toString(): string { return 'a'; } }
enum Suit { case Hearts; }
final class NotInvokable {}
class Open {}

function failures(NoText $n, Text $t, mixed $m, callable $c, object $o, NotInvokable $ni, Open $op, int $i, string $s, NoText|Text $either): void {
    $cast = (string) $n;
    $caseCast = (string) Suit::Hearts;
    $textCast = (string) $t;
    $eitherCast = (string) $either;
    $mixedCast = (string) $m;
    $objectCast = (string) $o;
    $intCall = $i();
    $finalCall = $ni();
    $openCall = $op();
    $mixedCall = $m();
    $callableCall = $c();
    $stringCall = $s();
    $known = KNOWN;
    $via = VIA;
    $classConstant = \Other\Klass::X;
    $elsewhere = ELSEWHERE;
    $qualified = \Unresolved\MISSING;
    $unqualified = MISSING;
    $foreign = \Other\MISSING;
    $named = constant('Other\MISSING');
}
