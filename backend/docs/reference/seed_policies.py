from app import create_app
from app.extensions import db
from app.Models.SystemConfigModel import SystemConfigModel
from datetime import datetime, timezone

def seed_policies():
    app = create_app()
    with app.app_context():
        policies = [
            # CONSORED
        ]

        for p in policies:
            existing = SystemConfigModel.query.filter_by(config_key=p["config_key"]).first()
            if not existing:
                now = datetime.now(timezone.utc)
                new_conf = SystemConfigModel(
                    # CONSORED
                )
                db.session.add(new_conf)

        db.session.commit()
        print("Policies seeded.")


if __name__ == "__main__":
    seed_policies()