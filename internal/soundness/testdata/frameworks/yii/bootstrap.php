<?php

use yii\web\Application;

define('YII_ENABLE_ERROR_HANDLER', false);
require $vendor . '/yiisoft/yii2/Yii.php';
new Application(array_merge(require __DIR__ . '/config/web.php', ['vendorPath' => $vendor, 'runtimePath' => $work]));
foreach ([
    'CREATE TABLE person (id INTEGER PRIMARY KEY, name TEXT NOT NULL, created_at INTEGER)',
    'CREATE TABLE article (id INTEGER PRIMARY KEY, title TEXT NOT NULL, score REAL, person_id INTEGER)',
    "INSERT INTO person VALUES (1, 'Ada', 5), (2, 'Bo', NULL)",
    "INSERT INTO article VALUES (1, 'One', 2.5, 1), (2, 'Two', NULL, NULL)",
] as $statement) {
    Yii::$app->db->createCommand($statement)->execute();
}
