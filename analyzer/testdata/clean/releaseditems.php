<?php

namespace ReleasedItems;

final class Dying
{
    public function __construct(private \Closure $call)
    {
    }

    public function __destruct()
    {
        ($this->call)();
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function cast(bool &$go, \Closure $stop): void
{
    $all = [1 => new Dying($stop), 'k' => 1];
    $go = true;
    $all['1'] = 2;
    show($go === true);
    $all = ['' => new Dying($stop), 'k' => 1];
    $go = true;
    $all[null] = 2;
    show($go === true);
    $all = [1 => new Dying($stop), 'k' => 1];
    $go = true;
    $all[true] = 2;
    show($go === true);
}

function optional(bool &$go, \Closure $stop, bool $some): void
{
    $all = ['a' => 1];
    if ($some) {
        $all['k'] = new Dying($stop);
    }
    $go = true;
    $all['k'] = 2;
    show($go === true);
}

/** @param array{a: int, ...<string, Dying>} $all */
function unsealed(bool &$go, array $all): void
{
    $go = true;
    $all['k'] = 2;
    show($go === true);
}

function computed(bool &$go, \Closure $stop, string $key): void
{
    $all = ['k' => new Dying($stop), 'a' => 1];
    $go = true;
    $all[$key] = 2;
    show($go === true);
}

function nested(bool &$go, \Closure $stop): void
{
    $all = ['k' => ['in' => new Dying($stop)], 'a' => 1];
    $go = true;
    unset($all['k']['in']);
    show($go === true);
}

function repeated(bool &$go, \Closure $stop, int $turns): void
{
    $all = ['a' => 1, 'k' => new Dying($stop)];
    $key = 'a';
    for ($i = 0; $i < $turns; $i++) {
        $go = true;
        $all[$key] = 2;
        show($go === true);
        $key = 'k';
    }
}

$go = true;
$stop = function () use (&$go): void {
    $go = false;
};
cast($go, $stop);
optional($go, $stop, true);
unsealed($go, ['a' => 1, 'k' => new Dying($stop)]);
computed($go, $stop, 'k');
repeated($go, $stop, 2);
nested($go, $stop);
