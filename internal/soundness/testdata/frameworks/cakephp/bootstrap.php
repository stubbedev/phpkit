<?php

use Cake\Core\Configure;
use Cake\Datasource\ConnectionManager;

require $vendor . '/cakephp/cakephp/src/functions.php';
Configure::write(require __DIR__ . '/config/app.php');
Configure::write('App.encoding', 'UTF-8');
Configure::write('App.paths.templates', [$work . '/']);
ConnectionManager::setConfig('default', ['className' => Cake\Database\Connection::class, 'driver' => Cake\Database\Driver\Sqlite::class, 'database' => ':memory:']);
$connection = ConnectionManager::get('default');
foreach ([
    'CREATE TABLE articles (id INTEGER PRIMARY KEY, title VARCHAR(255) NOT NULL, body TEXT, published BOOLEAN NOT NULL, rating DECIMAL(4,2), score FLOAT NOT NULL, options JSON NOT NULL, created DATETIME, printed_on DATE NOT NULL, opens_at TIME NOT NULL, person_id INTEGER)',
    'CREATE TABLE people (id INTEGER PRIMARY KEY, name VARCHAR(255) NOT NULL)',
    'CREATE TABLE remarks (id INTEGER PRIMARY KEY, text VARCHAR(255) NOT NULL, article_id INTEGER NOT NULL)',
    'CREATE TABLE tags (id INTEGER PRIMARY KEY, label VARCHAR(255) NOT NULL)',
    'CREATE TABLE articles_tags (id INTEGER PRIMARY KEY, article_id INTEGER NOT NULL, tag_id INTEGER NOT NULL)',
    "INSERT INTO people VALUES (1, 'Ada')",
    "INSERT INTO articles VALUES (1, 'One', 'text', 1, 4.5, 2.5, '{\"a\":1}', '2024-01-02 03:04:05', '2024-01-02', '08:30:00', 1), (2, 'Two', NULL, 0, NULL, 3, '5', NULL, '2024-01-03', '09:00:00', NULL)",
    "INSERT INTO remarks VALUES (1, 'Good', 1), (2, 'Bad', 1)",
    "INSERT INTO tags VALUES (1, 'php')",
    'INSERT INTO articles_tags VALUES (1, 1, 1)',
] as $statement) {
    $connection->execute($statement);
}
