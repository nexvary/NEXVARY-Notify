# ربط مشروع جديد في مختبر محلي

هذه نسخة قيد التأهيل. شغّل PostgreSQL محليًا واضبط DATABASE_URL لقاعدة اختبار مستقلة. ابنِ الخدمة بأمر go build -o notifyctl . وأضف المجلد إلى PATH. نفّذ notifyctl migrate ثم شغّل notifyctl server وnotifyctl worker في طرفيتين منفصلتين. ثبّت requests في بيئة Python للمثال.

من جذر المشروع نفّذ الأوامر التالية في Bash. استغرق التسجيل والإرسال 1.53 ثانية في مختبر جاهز. لا يشمل القياس تثبيت المتطلبات أو تشغيل الخادم.

```bash
set +x
read -r app sender_id NEXVARY_NOTIFY_TOKEN < <(notifyctl app create sandbox demo testing mail.received)
read -r _ device user < <(notifyctl device "$app" alice)
export NEXVARY_NOTIFY_TOKEN NEXVARY_NOTIFY_ENABLED=true NEXVARY_NOTIFY_URL=http://127.0.0.1:8080
PYTHONPATH=sdk/python python examples/send.py
unset NEXVARY_NOTIFY_TOKEN user
```

افصل كل مؤسسة ومنتج وبيئة بتطبيق مستقل. استخدم معرفًا داخليًا للمستخدم واعتمادًا مستقلًا لكل جهاز. احتفظ برمز المرسل على الخادم. أرسل الحدث بعد تثبيت المعاملة، وأعد استخدام معرّف الحدث والحمولة نفسها عند إعادة المحاولة. يتولى عامل المشروع إعادة المحاولة وحده. عند 429 احترم مهلة الخادم. صحّح أخطاء 400 و401 و403 قبل المحاولة مجددًا.

استجابة 202 تعني قبول الحدث. تأكيد الجهاز والقراءة عمليتان منفصلتان. لا تضع محتوى حساسًا في الإشعار. تحقّق من الصلاحيات عند فتح المورد. أوقف العمال القدامى قبل الترقية واحتفظ بنسخة احتياطية. بعد الاستعادة راجع الطوابير وأصدر اعتمادات جديدة. يتطلب إلغاء وصول ntfy إزالة صلاحية الوسيط بشكل مستقل.
