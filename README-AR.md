# ربط NEXVARY Notify محليًا

هذه نسخة ألفا داخلية. استخدم بيانات اصطناعية فقط. تحتاج Go 1.24.5 وDocker Compose وOpenSSL وPython مع requests. ابدأ من جذر المشروع في Bash. ينشئ التثبيت كلمة مرور محلية عشوائية. لا ترفع ملف البيئة.

```bash
./install.sh
ctl() { docker compose exec -T api /notifyctl "$@"; }
ctl doctor
read -r app sid sender < <(ctl app create sandbox nexvary.demo testing mail.received)
read -r _ device user < <(ctl device "$app" alice)
read -r _ aid admin < <(ctl admin "$app")
export NEXVARY_NOTIFY_ENABLED=true NEXVARY_NOTIFY_URL=http://127.0.0.1:8084
NEXVARY_NOTIFY_TOKEN="$sender" PYTHONPATH=sdk/python python examples/send.py
sleep 1
curl -fsS -H "Authorization: Bearer $user" "$NEXVARY_NOTIFY_URL/api/v1/notifications"
```

افتح http://127.0.0.1:8084 واختر المستخدم وأدخل قيمة user من طرفية خاصة. اضغط تحديث لمشاهدة الأحداث الجديدة. استخدم قيمة admin للوحة الإدارة فقط. احتفظ برمز الإرسال على الخادم. في نهاية التجربة نفذ الأوامر التالية.

```bash
ctl device revoke "$device"
ctl queue status
ctl doctor
unset user sender admin
```

تُحفظ الأحداث والطوابير معًا في PostgreSQL. الاعتماد على معرّف حدث ثابت يمنع التكرار داخل التطبيق. قبول القناة لا يثبت وصول الجهاز أو القراءة. افحص سجلات الحالة بأمر delivery inspect مع معرّف الحدث. راجع SECURITY.md قبل أي توسيع لنطاق التشغيل. تكاملات المنتجات تجارب محلية فقط.

للنسخ استخدم ./backup.sh مع مسار جديد خارج المستودع على وسيط مشفر. يستعيد ./restore.sh النسخة في قاعدة جديدة تبدأ بـ restore_ وتبقى معزولة للمراجعة. يحفظ ./uninstall.sh وحدات البيانات. قبل الترقية راجع توافق المخطط ودليل التراجع. لا توجد موافقة إنتاج.
