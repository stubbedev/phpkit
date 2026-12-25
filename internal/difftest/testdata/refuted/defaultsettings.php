<?php

use Symfony\Component\ErrorHandler\Debug;
use Symfony\Component\ErrorHandler\DebugClassLoader;

$settings = ['display_errors' => ini_get('display_errors'), 'zend.assertions' => ini_get('zend.assertions')];
$reported = error_reporting();
$raised = [];
set_error_handler(static function (int $level, string $message) use (&$raised): bool {
    $raised[] = $message;

    return true;
});
Debug::enable();
restore_exception_handler();
restore_error_handler();
DebugClassLoader::disable();
restore_error_handler();
error_reporting($reported);
foreach ($settings as $name => $value) {
    ini_set($name, $value);
}

return $raised === [];
