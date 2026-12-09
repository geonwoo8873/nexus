#!/usr/bin/env bash

set -e

function start_compose() {
    cd ../
    docker compose up -d
}

function stop_compose() {
    cd ../
    echo "Stopping Docker Compose services..."
    docker compose stop
}

function restart_compose() {
    cd ../
    echo "Restarting Docker Compose services..."
    docker compose restart
}

down_compose() {
    echo "This will remove all Docker Compose services and volumes."
    read -r -p "Really remove Docker Compose services? (y/n): " answer

    case "$answer" in
        [yY]) cd ../ || return; docker compose down -v ;;
        [nN]) echo "Skipped removing Docker Compose services." ;;
        *) echo "Invalid option.";;
    esac

    echo "WARNING: All Docker Compose services have been removed."
    read -r -p "You want to remove Docker resources? (y/n): " answer
    
    case "$answer" in
        [yY]) docker system prune -f;;
        [nN]) echo "Skipped removing Docker resources.";;
        *) echo "Invalid option.";;
    esac
}

down_compose