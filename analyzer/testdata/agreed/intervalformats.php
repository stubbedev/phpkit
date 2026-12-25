<?php
namespace Agreed\Intervalformats;
class Own extends \DateInterval { }
function f(\DateInterval $i, Own $o, string $any, \DateTime $a, \DateTime $b): void {
    \Agreed\shown($i->format('%d'));
    \Agreed\shown($i->format('%Y'));
    \Agreed\shown($i->format('%F'));
    \Agreed\shown($i->format('%d %y'));
    \Agreed\shown($i->format('%y%m'));
    \Agreed\shown($i->format('%a'));
    \Agreed\shown($i->format('%R'));
    \Agreed\shown($i->format('%r'));
    \Agreed\shown($i->format('%R%a'));
    \Agreed\shown($i->format('%R%y'));
    \Agreed\shown($i->format('%%'));
    \Agreed\shown($i->format('days'));
    \Agreed\shown($i->format(''));
    \Agreed\shown($i->format($any));
    \Agreed\shown($i->format('%d days'));
    \Agreed\shown($o->format('%d'));
    \Agreed\shown(date_interval_format($i, '%d'));
    \Agreed\shown($a->diff($b)->format('%a'));
    \Agreed\shown($i->format(rand(0, 1) ? '%d' : '%h'));
    \Agreed\shown($i->format(rand(0, 1) ? '%d' : 'x'));
    if ($any !== '') { \Agreed\shown($i->format($any)); }
}
/** @param numeric-string $n */
function num(string $n): void {}
/** @param non-empty-string $n */
function ne(string $n): void {}
function g(\DateInterval $i): void {
    num($i->format('%d')); num($i->format('%I')); num($i->format('%d days')); num($i->format('%a')); num($i->format('%r%s')); num($i->format('%r'));
    ne($i->format('%r')); ne($i->format('%d')); ne($i->format('%')); ne($i->format('%a'));
}
