<?php
const NAME = 'other';
function f(string $any): void
{
    require __DIR__ . '/' . NAME . '.php';
    require_once dirname(__DIR__) . '/lib/there.php';
    include 'beside.php';
    include 'absent.php';
    include __DIR__ . '/../lib/absent.php';
    include __FILE__;
    include '/etc/absent.php';
    include $any;
    include "$any.php";
    include '';
}
