<?php

namespace App;

class Square extends Shape
{
    public function area(): string { return 'x'; }

    public function fixed(): void {}

    private function shown(): void {}

    public const int UNIT = 1;

    public string $sides = '';
}

function uses(Square $s, string $count): void
{
    $s->scale(1.5, 'x');
    $s->scale();
    (new Shape())->sides = 'x';
    $s->old();
    $s->secret();
    $s->missing();
    count_all('x');
    count(1);
    strlen(1, 2, 3);
    echo $undefined;
}
