for i in {1..10000}; do
    curl -s http://localhost:8000 > /dev/null
done
echo "Completed 10,000 requests."