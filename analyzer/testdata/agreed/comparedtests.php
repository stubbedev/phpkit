<?php
namespace Agreed\Comparedtests;
use function Agreed\shown;
class Missing extends \Exception {}
class Busy extends \Exception {}
function told(Missing $e): void {}
function switched(\Throwable $e): void {
    switch ($e) {
        case $e instanceof Missing: told($e); break;
        case $e instanceof Busy: shown($e); break;
        default: shown($e);
    }
}
function compared(\Throwable $e): void {
    if ($e == ($e instanceof Missing)) { told($e); }
    if ($e != ($e instanceof Missing)) { return; }
    told($e);
}
