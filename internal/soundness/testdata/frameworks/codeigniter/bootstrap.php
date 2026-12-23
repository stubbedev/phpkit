<?php

use App\Database\Migrations\CreateLibrary;
use CodeIgniter\Boot;
use Config\Database;
use Config\Paths;

mkdir("$work/cache");
$framework = $vendor . '/codeigniter4/framework/';
$_SERVER['CI_ENVIRONMENT'] = 'testing';
$_SERVER['database.tests.DBPrefix'] = '';
define('ENVIRONMENT', 'testing');
define('CI_DEBUG', false);
define('HOMEPATH', $framework);
define('CONFIGPATH', $framework . 'app/Config/');
define('FCPATH', $framework . 'public/');
define('ROOTPATH', $framework);
define('SYSTEMPATH', $framework . 'system/');
define('CIPATH', $framework);
define('WRITEPATH', $work . '/');
define('TESTPATH', $framework . 'tests/');
define('SUPPORTPATH', $framework . 'tests/');
define('COMPOSER_PATH', $vendor . '/autoload.php');
define('VENDORPATH', $vendor . '/');
define('APPPATH', $framework . 'app/');
require CONFIGPATH . 'Paths.php';
require SYSTEMPATH . 'Boot.php';
Boot::bootTest(new Paths());
restore_error_handler();
require __DIR__ . '/database/CreateLibrary.php';
(new CreateLibrary(Database::forge()))->up();
$row = ['title' => 'One', 'body' => 'text', 'published' => 1, 'rating' => 4.5, 'score' => 2.5, 'options' => '{"a":1}', 'flags' => '[1,2]', 'labels' => 'a,b', 'website' => 'https://example.test/', 'created_at' => '2024-01-02 03:04:05', 'printed_at' => '2024-01-02 03:04:05'];
Database::connect()->table('articles')->insert($row);
Database::connect()->table('articles')->insert(['title' => 'Two', 'body' => null, 'published' => 0, 'rating' => null, 'created_at' => null] + $row);
