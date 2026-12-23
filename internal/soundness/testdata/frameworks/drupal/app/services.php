<?php

namespace App;

function services(): void
{
    $manager = \Drupal::service('entity_type.manager');
    $time = \Drupal::service('datetime.time');
    $database = \Drupal::service('database');
    $renderer = \Drupal::service('renderer');
    $modules = \Drupal::service('module_handler');
    $logger = \Drupal::service('logger.factory');
    $formatter = \Drupal::service('date.formatter');
    $password = \Drupal::service('password');
    $token = \Drupal::service('token');
    $state = \Drupal::service('state');
    $cache = \Drupal::service('cache.default');
    $messenger = \Drupal::service('messenger');
    $languages = \Drupal::service('language_manager');
    $fromContainer = \Drupal::getContainer()->get('entity_field.manager');
    $config = \Drupal::service('config.factory');
    $user = \Drupal::currentUser();
    $request = \Drupal::request();
    $system = \Drupal::config('system.site');
    $now = $time->getRequestTime();
    $has = \Drupal::hasService('state');
}
