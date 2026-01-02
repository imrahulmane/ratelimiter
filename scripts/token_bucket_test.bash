#!/bin/bash
echo "=== Distributed Rate Limiter Test Suite ==="

REDIS_FLUSH="docker exec \$(docker ps | grep redis | awk '{print \$1}') redis-cli FLUSHALL"

echo ""
echo "1. ATOMICITY TEST - 15 requests across 3 servers"
eval $REDIS_FLUSH
for i in {1..5}; do curl -s http://localhost:8080/token/atomicity & done
for i in {1..5}; do curl -s http://localhost:8081/token/atomicity & done
for i in {1..5}; do curl -s http://localhost:8082/token/atomicity & done
wait | sort | uniq -c

echo ""
echo "2. BURST TEST - 50 rapid requests"
eval $REDIS_FLUSH
for i in {1..50}; do curl -s http://localhost:8080/token/burst & done
wait | sort | uniq -c

echo ""
echo "3. REFILL TEST"
eval $REDIS_FLUSH
for i in {1..10}; do curl -s http://localhost:8080/token/refill; done
echo "Sleeping 1 second..."
sleep 1
for i in {1..5}; do curl -s http://localhost:8080/token/refill; done

echo ""
echo "=== Tests Complete ==="