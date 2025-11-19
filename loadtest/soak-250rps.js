import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');
const latency = new Trend('latency');
const successCounter = new Counter('successful_requests');
const errorCounter = new Counter('failed_requests');

// Test configuration - Soak Test 250 RPS
export const options = {
  // Soak test: constant load ยาวๆ
  scenarios: {
    constant_rps: {
      executor: 'constant-arrival-rate',
      rate: 250,                   // 250 requests per second 🚀
      timeUnit: '1s',
      duration: '30m',             // รัน 30 นาที (soak test)
      preAllocatedVUs: 50,         // VUs เริ่มต้น (มากขึ้นสำหรับ high load)
      maxVUs: 500,                 // VUs สูงสุด (ถ้า latency สูง)
    },
  },
  
  // Thresholds - เงื่อนไข pass/fail
  thresholds: {
    'http_req_duration': [
      'p(95)<1000',              // 95% ของ requests ต้องเร็วกว่า 1s
      'p(99)<2000',              // 99% ของ requests ต้องเร็วกว่า 2s
    ],
    'http_req_failed': ['rate<0.05'],  // error rate ต้องต่ำกว่า 5%
    'errors': ['rate<0.05'],           // custom error rate ต้องต่ำกว่า 5%
  },
  
  // Tags สำหรับ metrics
  tags: {
    test_type: 'soak',
    target_rps: '250',
    app: 'appv2',
  },
};

// Base URL
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const HOST_HEADER = __ENV.HOST_HEADER || 'appv2.default.svc.cluster.local';

export default function () {
  const url = `${BASE_URL}/hello-world`;
  
  const params = {
    headers: {
      'Host': HOST_HEADER,
      'Content-Type': 'application/json',
    },
    tags: {
      name: 'HelloWorld',
    },
  };

  // Send request
  const startTime = Date.now();
  const response = http.get(url, params);
  const duration = Date.now() - startTime;

  // Record custom metrics
  latency.add(duration);

  // Check response
  const checkResult = check(response, {
    'status is 200': (r) => r.status === 200,
    'response time < 1s': (r) => r.timings.duration < 1000,
    'response has message': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.message !== undefined;
      } catch (e) {
        return false;
      }
    },
  });

  // Record success/failure
  if (checkResult) {
    successCounter.add(1);
  } else {
    errorCounter.add(1);
    errorRate.add(1);
    console.log(`❌ Request failed: ${response.status} - ${response.body}`);
  }

  // Small sleep to avoid hammering (optional for arrival rate)
  // sleep(0.01);
}

// Setup function - runs once at the beginning
export function setup() {
  console.log('🚀 Starting Soak Test - 250 RPS');
  console.log(`📍 Target: ${BASE_URL}`);
  console.log(`🏷️  Host: ${HOST_HEADER}`);
  console.log(`⏱️  Duration: 30 minutes`);
  console.log(`📊 Expected Total Requests: ~450,000`);
  console.log('⚠️  High load test - monitor pod scaling!');
  console.log('─'.repeat(50));
}

// Teardown function - runs once at the end
export function teardown(data) {
  console.log('─'.repeat(50));
  console.log('✅ Soak Test Completed!');
  console.log(`📊 Check the summary above for results`);
}