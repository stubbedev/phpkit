<?php
namespace Defines;

define('Defines\ONCE', 1);
define('Defines\TWICE', 1);
define('Defines\TWICE', 2);
if (!defined('Defines\GUARDED')) {
    define('Defines\GUARDED', 1);
}
define('Defines\GUARDED', 2);
$name = 'Defines\COMPUTED';
define($name, 1);
