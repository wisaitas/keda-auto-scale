ดูการตั้งค่าปัจจุบันแล้ว ผมมีวิธีที่ดีกว่าสำหรับ KEDA autoscaling หลายแบบเลยครับ:
🎯 แนะนำที่สุด: KEDA HTTP Add-on
สำหรับ HTTP workload โดยเฉพาะ แนะนำให้ใช้ KEDA HTTP Add-on แทน Prometheus เพราะ:
✅ ข้อดี:
Scale to Zero ได้จริง - รองรับ idle period และ queue requests ระหว่าง cold start
เร็วกว่า - ตรวจจับ traffic แบบ real-time ผ่าน interceptor (ไม่ต้อง scrape)
แม่นยำกว่า - วัด requests ต่อ pod โดยตรง
ไม่ต้องติดตั้ง Prometheus - ลดความซับซ้อน
📋 ตัวอย่างการใช้:
apiVersion: v1kind: ConfigMapmetadata: name: keda-http-add-on-configdata: config.yaml: | servingPort: 8080---apiVersion: http.keda.sh/v1alpha1kind: HTTPScaledObjectmetadata: name: app-http-scaledobjectspec: scaleTargetRef: name: app service: app-service port: 8081 replicas: min: 0 # Scale to zero ได้! max: 10 targetPendingRequests: 100 # Scale เมื่อมี pending requests > 100 scaledownPeriod: 300 # 5 นาที ก่อน scale down scalingMetric: requestRate: granularity: 1s # วัดทุกวินาที targetValue: 50 # 50 requests/sec ต่อ pod window: 1m # ดูค่าเฉลี่ย 1 นาที
📦 ติดตั้ง HTTP Add-on:

# Install KEDA HTTP Add-onhelm install http-add-on kedacore/keda-add-ons-http --namespace keda

🔄 ทางเลือกที่ 2: ใช้ CPU/Memory Metrics (ง่ายที่สุด)
ถ้าไม่ต้องการความซับซ้อน ใช้ metrics-server ของ Kubernetes:
apiVersion: keda.sh/v1alpha1kind: ScaledObjectmetadata: name: app-scaledobjectspec: scaleTargetRef: name: app minReplicaCount: 1 maxReplicaCount: 10 triggers: - type: cpu metricType: Utilization metadata: value: "70" # Scale เมื่อ CPU > 70% - type: memory metricType: Utilization metadata: value: "80" # Scale เมื่อ Memory > 80%
✅ ข้อดี:
ไม่ต้องติดตั้งอะไรเพิ่ม (metrics-server มีอยู่แล้วใน cluster)
ง่าย เสถียร
Scale ตาม resource ที่ใช้จริง
❌ ข้อเสีย:
ไม่ scale to zero ได้
อาจช้ากว่าการวัด requests โดยตรง
📊 ทางเลือกที่ 3: ปรับปรุง Prometheus Query
ถ้าต้องการใช้ Prometheus ต่อ ให้ปรับปรุง query ให้แม่นยำกว่าเดิม:
apiVersion: keda.sh/v1alpha1kind: ScaledObjectmetadata: name: app-scaledobjectspec: scaleTargetRef: name: app minReplicaCount: 1 maxReplicaCount: 10 pollingInterval: 5 # เช็คทุก 5 วินาที (เร็วขึ้น) cooldownPeriod: 60 # Scale down เร็วขึ้น advanced: horizontalPodAutoscalerConfig: behavior: scaleDown: stabilizationWindowSeconds: 60 policies: - type: Percent value: 50 # Scale down ทีละ 50% periodSeconds: 60 scaleUp: stabilizationWindowSeconds: 0 policies: - type: Percent value: 100 # Scale up เร็ว (double) periodSeconds: 15 - type: Pods value: 2 # หรือเพิ่มทีละ 2 pods periodSeconds: 15 selectPolicy: Max triggers: # ใช้ RPS (Requests Per Second) แทน RPM - type: prometheus metadata: serverAddress: http://prometheus.default.svc.cluster.local:9090 metricName: http_requests_per_second # RPS per pod โดยเฉลี่ย query: | sum(rate(http_requests_total{app="app"}[2m])) / count(kube_pod_info{pod=~"app-.\*"}) threshold: "10" # 10 RPS ต่อ pod # Trigger สำรอง: Response time - type: prometheus metadata: serverAddress: http://prometheus.default.svc.cluster.local:9090 metricName: http_response_time_p95 # P95 latency > 500ms = ต้อง scale query: | histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket{app="app"}[2m])) by (le) ) threshold: "0.5" # 500ms
🎯 ปรับปรุงที่สำคัญ:
Scale per Pod - คำนวณ RPS ต่อ pod แทนรวมทั้งหมด
ใช้ Response Time - Scale ตาม latency ด้วย (ถ้าช้า = ต้อง scale)
Advanced Scaling Behavior - Scale up เร็ว, scale down ช้า
Shorter Windows - ใช้ [2m] แทน [1m] สำหรับความเสถียร
🚀 ทางเลือกที่ 4: Istio/Envoy Metrics (สำหรับ Service Mesh)
ถ้ามี Istio/Envoy:
triggers:- type: prometheus metadata: serverAddress: http://prometheus.default.svc.cluster.local:9090 query: | sum(rate(istio_requests_total{ destination_service_name="app", response_code=~"2.." }[1m])) threshold: "100"
🎯 สรุปและแนะนำ:
วิธี ความเหมาะสม ความซับซ้อน Scale to Zero
HTTP Add-on ⭐⭐⭐⭐⭐ ต่ำ ✅
CPU/Memory ⭐⭐⭐⭐ ต่ำมาก ❌
Prometheus (ปรับปรุง) ⭐⭐⭐ ปานกลาง ❌
Istio Metrics ⭐⭐⭐⭐ สูง ❌
💡 คำแนะนำสุดท้าย:
สำหรับ use case ของคุณ (HTTP API) แนะนำ KEDA HTTP Add-on เป็นอันดับแรก เพราะ:
ตรงกับ workload ที่สุด
Scale to zero ได้ (ประหยัด cost)
ไม่ต้อง maintain Prometheus
Response time ดีกว่า
