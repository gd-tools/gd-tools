<?php
// Created by gd-tools - do not edit.

add_action('phpmailer_init', static function ($mailer) {
    $mailer->isSMTP();

    $mailer->Host       = getenv('SMTP_HOST');
    $mailer->Port       = (int) getenv('SMTP_PORT');
    $mailer->SMTPAuth   = true;
    $mailer->SMTPSecure = 'tls';
    $mailer->Username   = getenv('SMTP_USER');
    $mailer->Password   = getenv('SMTP_PASSWORD');

    $mailer->setFrom(
        getenv('SMTP_USER'),
        getenv('SMTP_NAME')
    );
});

