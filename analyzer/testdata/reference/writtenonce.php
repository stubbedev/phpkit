<?php

namespace WrittenOnce;

final class Known
{
    public int $n = 0;
}

function unknownClasses(): void
{
    Nope::$list[] = 1;
    Nope::$map['a']['b'] = 1;
    Nope::$text .= 'x';
    Nope::$value ??= 1;
    Nope::$n++;
    foreach ([1] as Nope::$list[]) {
        echo 1;
    }
    (new Missing())->text .= 'x';
    missing()->text .= 'x';
    Nope::made()[0]->text .= 'x';
}

function unknownProperties(Known $known, ?Known $either): void
{
    Known::$list[] = 1;
    Known::$text .= 'x';
    $known->n->text .= 'x';
    $either->n += 1;
}

function separate(Known $known, Known $other): void
{
    Nope::$a = Nope::$b;
    Nope::$c .= Nope::$c;
    $known->missing = $other->missing;
}
